package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/ndx-au/MoBlend/internal/compile"
	"github.com/ndx-au/MoBlend/internal/project"
	"github.com/ndx-au/MoBlend/internal/resources"
	"github.com/ndx-au/MoBlend/internal/spec"
)

// ApplyOptions runs a compiled declaration against a pristine pack extract.
type ApplyOptions struct {
	Blender        string
	Parent         string
	Artifacts      compile.Artifacts
	Decl           spec.Declaration
	Mode           string // preview (default) or render
	RenderFrame    int
	FrameSpecified bool // distinguish an explicit frame 0 from omission
	Timeout        time.Duration
	Resolved       *project.Resolved            // optional load-time provenance written before success
	ResourceMap    map[string]map[string]string // optional runtime uuid -> role -> abs file path
	Progress       io.Writer                    // optional progress path notice
	Resume         string                       // reuse the exact sequence job at this path
	ReuseFrom      string                       // copy proven unchanged frames from a completed job
}

// ApplyResult paths from a successful apply/render.
type ApplyResult struct {
	Shot           string   `json:"shot,omitempty"`
	JobDir         string   `json:"job_dir"`
	Blend          string   `json:"blend,omitempty"`
	PNG            string   `json:"png,omitempty"`
	Frames         []string `json:"frames,omitempty"`
	Manifest       string   `json:"manifest,omitempty"`
	Args           []string `json:"args,omitempty"`
	Progress       string   `json:"progress,omitempty"`
	RenderedFrames []int    `json:"rendered_frames,omitempty"`
	ReusedFrames   []int    `json:"reused_frames,omitempty"`
}

// RunApply launches Blender with trusted artifacts and verifies job outputs.
func RunApply(ctx context.Context, opt ApplyOptions) (out ApplyResult, runErr error) {
	if opt.Timeout == 0 {
		opt.Timeout = 5 * time.Minute
	}
	render := opt.Mode == "render"
	resuming := opt.Resume != ""
	if (resuming || opt.ReuseFrom != "") && (!render || (resuming && (opt.Parent != "" || opt.ReuseFrom != ""))) {
		return out, fmt.Errorf("resume requires an existing render job and cannot be combined with --out or --reuse-from")
	}
	jobDir := opt.Resume
	var err error
	if resuming {
		jobDir, err = filepath.Abs(jobDir)
		if err == nil {
			err = checkJobFolders(jobDir)
		}
	} else {
		jobDir, err = JobDir(opt.Parent)
		if err == nil {
			jobDir, err = filepath.Abs(jobDir)
		}
	}
	if err != nil {
		return out, err
	}
	out.JobDir = jobDir
	if opt.Resolved != nil {
		out.Shot = opt.Resolved.Shot
	}
	outDir := filepath.Join(jobDir, "out")
	var lock *os.File
	if render {
		lock, err = LockJob(jobDir)
		if err != nil {
			return out, err
		}
		defer lock.Close()
	}
	var monitor frameMonitor
	defer func() {
		if runErr != nil && (!resuming || monitor.ready) {
			_ = WriteFailedMarker(outDir, "RUN_FAILED", runErr.Error(), out.Shot)
		}
	}()

	doc, err := Doctor(ctx, opt.Blender)
	if err != nil {
		return out, err
	}
	var progress SequenceProgress
	if render {
		progress, err = identifySequence(opt, doc)
		if err != nil {
			return out, err
		}
	}
	if resuming {
		prior, err := ReadSequenceProgress(jobDir)
		if err != nil {
			return out, fmt.Errorf("read resume job: %w", err)
		}
		if prior.IdentitySHA256 != progress.IdentitySHA256 {
			return out, fmt.Errorf("resume job identity does not match current render inputs")
		}
		if err := verifyJobInputs(jobDir, opt, progress.Identity); err != nil {
			return out, err
		}
		if len(prior.Frames) > 0 {
			if err := prior.checkReusableRuntime(); err != nil {
				return out, err
			}
		}
		progress.Effective = prior.Effective
		for _, record := range prior.Frames {
			if err := CheckSequenceFrame(jobDir, record); err == nil {
				progress.Frames = append(progress.Frames, record)
			}
		}
	} else {
		if err := prepareJob(jobDir, opt.Artifacts, opt.Decl.Scene); err != nil {
			return out, err
		}
	}
	frame := opt.RenderFrame
	mode := "preview"
	if render {
		mode = "render"
	}
	extra := []string{
		"--out-dir", outDir,
		"--data", filepath.Join(outDir, opt.Artifacts.DataName),
		"--font", filepath.Join(jobDir, "fonts", "DejaVuSans.ttf"),
		"--pack", filepath.Join(jobDir, "base.blend"),
		"--mode", mode,
	}
	if len(opt.ResourceMap) > 0 {
		rmapPath := filepath.Join(jobDir, "resource_map.json")
		rmapBytes, err := json.MarshalIndent(opt.ResourceMap, "", "  ")
		if err != nil {
			return out, err
		}
		if err := os.WriteFile(rmapPath, append(rmapBytes, '\n'), 0o644); err != nil {
			return out, err
		}
		extra = append(extra, "--resource-map", rmapPath)
	}
	if hdri := opt.Decl.Scene.WorldHDRI; hdri != nil && hdri.ResourceUUID == "" {
		asset, err := resources.WorldHDRIResource(hdri.AssetID)
		if err != nil {
			return out, err
		}
		extra = append(extra, "--world-hdri", filepath.Join(jobDir, resources.WorldHDRIFile), "--world-hdri-sha256", asset.SHA256)
	}
	if render {
		framesDir := filepath.Join(outDir, "frames")
		if err := os.MkdirAll(framesDir, 0o755); err != nil {
			return out, err
		}
		if opt.ReuseFrom != "" {
			if err := prepareEditReuse(opt, &progress, framesDir); err != nil {
				return out, err
			}
		}
		monitor = frameMonitor{outDir: outDir, progress: progress, known: make(map[int]bool)}
		if !resuming {
			if err := writeProgress(outDir, progress); err != nil {
				return out, err
			}
		}
		out.Progress = filepath.Join(outDir, sequenceProgressName)
		if opt.Progress != nil {
			fmt.Fprintf(opt.Progress, "render job %s\nprogress %s\n", jobDir, out.Progress)
		}
		monitor.stage, err = os.MkdirTemp(outDir, ".render-*")
		if err != nil {
			return out, err
		}
		defer os.RemoveAll(monitor.stage)
		defer os.Remove(filepath.Join(outDir, filepath.Base(monitor.stage)+".blend"))
		extra = append(extra, "--render-stage", monitor.stage)
		skip := make([]int, 0, len(progress.Frames))
		for _, reused := range progress.Frames {
			monitor.known[reused.Frame] = true
			skip = append(skip, reused.Frame)
		}
		out.ReusedFrames = skip
		encoded, err := json.Marshal(skip)
		if err != nil {
			return out, err
		}
		extra = append(extra, "--skip-frames", string(encoded))
		if previous := progress.Effective; previous != nil {
			expected, err := json.Marshal(previous)
			if err != nil {
				return out, err
			}
			extra = append(extra, "--expected-settings", string(expected))
		}
	} else {
		if !opt.FrameSpecified && frame == 0 {
			frame = opt.Decl.Scene.FrameStart
		}
		extra = append(extra, "--render-frame", fmt.Sprintf("%d", frame))
	}
	options := Options{
		Blender:   doc.BlenderPath,
		Python:    filepath.Join(outDir, opt.Artifacts.ScriptName),
		ExtraArgs: extra,
		WorkDir:   jobDir,
		Timeout:   opt.Timeout,
		JobLock:   lock,
	}
	var res Result
	if render {
		res, err = runSequence(ctx, options, &monitor)
	} else {
		res, err = Run(ctx, options)
	}
	out.Args = res.Args
	if err != nil {
		return out, err
	}
	if render {
		if !monitor.ready {
			return out, fmt.Errorf("Blender did not report sequence runtime settings")
		}
		expected := opt.Decl.Scene.FrameEnd - opt.Decl.Scene.FrameStart + 1
		framesDir := filepath.Join(outDir, "frames")
		entries, err := os.ReadDir(framesDir)
		if err != nil {
			return out, err
		}
		if len(entries) != expected || len(monitor.progress.Frames) != expected {
			return out, fmt.Errorf("incomplete frame set: %d files, %d verified, want %d", len(entries), len(monitor.progress.Frames), expected)
		}
		reused := make(map[int]bool, len(out.ReusedFrames))
		for _, id := range out.ReusedFrames {
			reused[id] = true
		}
		for _, record := range monitor.progress.Frames {
			out.Frames = append(out.Frames, filepath.Join(framesDir, record.File))
			if !reused[record.Frame] {
				out.RenderedFrames = append(out.RenderedFrames, record.Frame)
			}
		}
	} else {
		out.PNG = filepath.Join(outDir, "preview.png")
		if err := validatePNG(out.PNG, opt.Decl.Scene.Resolution); err != nil {
			return out, fmt.Errorf("invalid preview png: %w", err)
		}
	}

	out.Blend = filepath.Join(outDir, "scene.blend")
	if st, err := os.Lstat(out.Blend); err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return out, fmt.Errorf("missing or invalid scene.blend")
	}
	if opt.Resolved != nil {
		dependencies, err := project.BuildDependencyManifest(*opt.Resolved)
		if err != nil {
			return out, err
		}
		data, err := json.MarshalIndent(dependencies, "", "  ")
		if err != nil {
			return out, err
		}
		if err := writeAtomic(filepath.Join(outDir, "dependencies.json"), append(data, '\n')); err != nil {
			return out, err
		}
	}
	effective, err := readRenderSettings(outDir, opt.Decl.Scene)
	if err != nil {
		return out, fmt.Errorf("verify Blender render settings: %w", err)
	}
	outputs := map[string]any{
		"render_settings": renderSettingsName,
		"blend":           "scene.blend",
		"mode":            mode,
	}
	if render {
		outputs["frame_count"] = len(out.Frames)
		outputs["frames_dir"] = "frames"
		outputs["progress"] = sequenceProgressName
		outputs["sequence_identity_sha256"] = progress.IdentitySHA256
		outputs["rendered_frames"] = out.RenderedFrames
		outputs["reused_frames"] = out.ReusedFrames
	} else {
		outputs["preview"] = "preview.png"
		outputs["frame"] = frame
	}
	if opt.Resolved != nil {
		outputs["shot"] = out.Shot
		outputs["dependencies"] = "dependencies.json"
	}
	if err := os.Remove(filepath.Join(outDir, "manifest.failed.json")); err != nil && !os.IsNotExist(err) {
		return out, err
	}
	if err := WriteSuccessManifest(outDir, mode, doc, opt.Decl, effective, outputs); err != nil {
		return out, err
	}
	out.Manifest = filepath.Join(outDir, "manifest.json")
	return out, nil
}

func prepareJob(jobDir string, art compile.Artifacts, scene spec.Scene) error {
	if hdri := scene.WorldHDRI; hdri != nil && hdri.ResourceUUID == "" {
		if err := resources.ExtractWorldHDRI(jobDir, hdri.AssetID); err != nil {
			return err
		}
	}
	if _, err := resources.ExtractBasePack(jobDir); err != nil {
		return err
	}
	if _, err := resources.ExtractFont(jobDir); err != nil {
		return err
	}
	return compile.WriteToDir(filepath.Join(jobDir, "out"), art)
}

func checkJobFolders(dir string) error {
	for _, subpath := range []string{".", "out", "out/frames"} {
		path := filepath.Join(dir, subpath)
		stat, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !stat.IsDir() {
			return fmt.Errorf("expected real job directory %s", path)
		}
	}
	return nil
}
