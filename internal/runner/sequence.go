package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"time"

	"github.com/ndx-au/MoBlend/internal/project"
	"github.com/ndx-au/MoBlend/internal/resources"
	"github.com/ndx-au/MoBlend/internal/spec"
)

const sequenceProgressName = "sequence_progress.json"

// SequenceIdentity separates render inputs from output locations and time budgets.
type SequenceIdentity struct {
	RunbookSHA256   string               `json:"runbook_sha256"`
	ScriptSHA256    string               `json:"script_sha256"`
	PackSHA256      string               `json:"pack_sha256"`
	FontSHA256      string               `json:"font_sha256"`
	HostSHA256      string               `json:"host_sha256"`
	Dependencies    []project.FileDigest `json:"dependencies,omitempty"`
	Shot            string               `json:"shot,omitempty"`
	Blender         DoctorReport         `json:"blender"`
	WorldHDRISHA256 string               `json:"world_hdri_sha256,omitempty"`
	Workload        spec.Scene           `json:"workload"`
}

// FrameRecord binds a complete decoded image to its frame and, for cross-edit
// reuse, to the source job's identity.
type FrameRecord struct {
	Frame          int    `json:"frame"`
	File           string `json:"file"`
	Resolution     [2]int `json:"resolution"`
	SHA256         string `json:"sha256"`
	SourceIdentity string `json:"source_identity_sha256,omitempty"`
}

// SequenceProgress is a versioned snapshot. Frames are sorted numerically.
type SequenceProgress struct {
	Version        int              `json:"version"`
	Identity       SequenceIdentity `json:"identity"`
	IdentitySHA256 string           `json:"identity_sha256"`
	Effective      *renderSettings  `json:"effective_settings,omitempty"`
	Frames         []FrameRecord    `json:"frames"`
}

func identifySequence(opt ApplyOptions, doc DoctorReport) (SequenceProgress, error) {
	var progress SequenceProgress
	pack, err := resources.BasePackSHA256()
	if err != nil {
		return progress, err
	}
	font, err := resources.FontSHA256()
	if err != nil {
		return progress, err
	}
	host, err := os.Hostname()
	if err != nil {
		return progress, err
	}
	// The machine ID disambiguates identically named Linux hosts. Hash it
	// together with the host tuple rather than disclosing the identifier.
	machineID, _ := os.ReadFile("/etc/machine-id")
	identity := SequenceIdentity{
		RunbookSHA256: hashBytes(opt.Artifacts.Data), ScriptSHA256: hashBytes(opt.Artifacts.Script),
		PackSHA256: pack, FontSHA256: font,
		Blender: doc, Workload: opt.Decl.Scene,
		HostSHA256: hashBytes([]byte(runtime.GOOS + "\x00" + runtime.GOARCH + "\x00" + host + "\x00" + string(machineID))),
	}
	if hdri := opt.Decl.Scene.WorldHDRI; hdri != nil {
		digest, err := worldHDRIDigest(opt.Decl)
		if err != nil {
			return progress, err
		}
		identity.WorldHDRISHA256 = digest
	}
	if opt.Resolved != nil {
		identity.Shot = opt.Resolved.Shot
		identity.Dependencies = slices.Clone(opt.Resolved.Digests)
		sort.Slice(identity.Dependencies, func(i, j int) bool { return identity.Dependencies[i].Path < identity.Dependencies[j].Path })
	}
	progress = SequenceProgress{Version: 1, Identity: identity, Frames: []FrameRecord{}}
	progress.IdentitySHA256, err = progress.identityHash()
	return progress, err
}

func (p SequenceProgress) checkReusableRuntime() error {
	if p.Effective == nil || p.Identity.Blender.BuildHash == "" {
		return fmt.Errorf("reuse requires recorded effective settings and a Blender build hash")
	}
	if p.Effective.Engine == spec.EngineEEVEE &&
		(p.Effective.GPUBackend == "" || p.Effective.GPURenderer == "" || p.Effective.GPUVersion == "") {
		return fmt.Errorf("EEVEE reuse requires a recorded GPU backend, renderer and version")
	}
	return nil
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (p SequenceProgress) identityHash() (string, error) {
	data, err := json.Marshal(p.Identity)
	if err != nil {
		return "", err
	}
	return hashBytes(data), nil
}

// ReadSequenceProgress loads and checks the identity of a job progress snapshot.
// Callers that may modify a job should hold LockJob.
func ReadSequenceProgress(jobDir string) (SequenceProgress, error) {
	var p SequenceProgress
	if err := readRegularJSON(filepath.Join(jobDir, "out", sequenceProgressName), &p); err != nil {
		return p, err
	}
	digest, err := p.identityHash()
	if err != nil || p.Version != 1 || digest != p.IdentitySHA256 {
		return p, fmt.Errorf("invalid render job progress identity")
	}
	last := 0
	for i, frame := range p.Frames {
		if (i > 0 && frame.Frame <= last) || frame.Frame < p.Identity.Workload.FrameStart ||
			frame.Frame > p.Identity.Workload.FrameEnd || frame.File != frameName(frame.Frame) ||
			frame.Resolution != p.Identity.Workload.Resolution || len(frame.SHA256) != 64 {
			return p, fmt.Errorf("invalid progress record for frame %d", frame.Frame)
		}
		last = frame.Frame
	}
	if len(p.Frames) > 0 && p.Effective == nil {
		return p, fmt.Errorf("frame progress has no effective render settings")
	}
	return p, nil
}

func frameName(frame int) string { return fmt.Sprintf("frame_%04d.png", frame) }

func readRegularJSON(path string, value any) error {
	file, err := openRegular(path)
	if err != nil {
		return err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 8<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, value)
}

func writeAtomic(path string, data []byte) error {
	return writeAtomicTo(path, func(file *os.File) error {
		_, err := file.Write(data)
		return err
	})
}

func writeAtomicTo(path string, write func(*os.File) error) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".moblend-pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = write(f); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	return syncDir(dir)
}

func syncDir(dir string) error {
	file, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer file.Close()
	return file.Sync()
}

func writeProgress(outDir string, p SequenceProgress) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(outDir, sequenceProgressName), append(data, '\n'))
}

func recordFrame(path string, frame int, size [2]int) (FrameRecord, error) {
	file, err := openRegular(path)
	if err != nil {
		return FrameRecord{}, err
	}
	defer file.Close()
	if err := decodePNG(file, size); err != nil {
		return FrameRecord{}, err
	}
	if _, err := file.Seek(0, 0); err != nil {
		return FrameRecord{}, err
	}
	digest, err := hashReader(file)
	if err != nil {
		return FrameRecord{}, err
	}
	return FrameRecord{Frame: frame, File: frameName(frame), Resolution: size, SHA256: digest}, nil
}

func hashRegularFile(path string) (string, error) {
	file, err := openRegular(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return hashReader(file)
}

func hashReader(file io.Reader) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// CheckSequenceFrame verifies the file on disk matches the decoded dimensions
// and recorded digest. A content-valid replacement still fails the digest check.
func CheckSequenceFrame(jobDir string, frame FrameRecord) error {
	if frame.File != frameName(frame.Frame) {
		return fmt.Errorf("invalid frame path")
	}
	got, err := recordFrame(filepath.Join(jobDir, "out", "frames", frame.File), frame.Frame, frame.Resolution)
	if err != nil {
		return err
	}
	if got.SHA256 != frame.SHA256 {
		return fmt.Errorf("frame %d digest changed", frame.Frame)
	}
	return nil
}

type frameMonitor struct {
	outDir   string
	stage    string
	ready    bool
	progress SequenceProgress
	known    map[int]bool
}

func (m *frameMonitor) collect() error {
	work := m.progress.Identity.Workload
	if !m.ready {
		settings, err := readRenderSettings(m.stage, work)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if m.progress.Effective != nil && *m.progress.Effective != settings {
			return fmt.Errorf("effective Blender render settings changed")
		}
		settingsData, err := json.Marshal(settings)
		if err != nil {
			return err
		}
		if err := writeAtomic(filepath.Join(m.outDir, renderSettingsName), append(settingsData, '\n')); err != nil {
			return err
		}
		if m.progress.Identity.Workload.FrameEnd-m.progress.Identity.Workload.FrameStart+1 != len(m.progress.Frames) {
			if err := os.Remove(filepath.Join(m.outDir, "manifest.json")); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		m.progress.Effective = &settings
		if err := writeProgress(m.outDir, m.progress); err != nil {
			return err
		}
		m.ready = true
	}
	dir := filepath.Join(m.outDir, "frames")
	for frame := work.FrameStart; frame <= work.FrameEnd; frame++ {
		if m.known[frame] {
			continue
		}
		stagePath := filepath.Join(m.stage, frameName(frame))
		record, err := recordFrame(stagePath, frame, work.Resolution)
		if os.IsNotExist(err) {
			break // Blender renders missing frames in order.
		}
		if err != nil {
			return fmt.Errorf("verify frame %d: %w", frame, err)
		}
		if err := os.Rename(stagePath, filepath.Join(dir, record.File)); err != nil {
			return err
		}
		if err := syncDir(dir); err != nil {
			return err
		}
		m.progress.Frames = append(m.progress.Frames, record)
		slices.SortFunc(m.progress.Frames, func(a, b FrameRecord) int { return a.Frame - b.Frame })
		if err := writeProgress(m.outDir, m.progress); err != nil {
			return err
		}
		m.known[frame] = true
	}
	return nil
}

func runSequence(ctx context.Context, opt Options, m *frameMonitor) (Result, error) {
	type finished struct {
		result Result
		err    error
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan finished, 1)
	go func() {
		result, err := Run(ctx, opt)
		done <- finished{result, err}
	}()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case result := <-done:
			return result.result, errors.Join(result.err, m.collect())
		case <-ticker.C:
			if err := m.collect(); err != nil {
				cancel()
				result := <-done
				return result.result, errors.Join(err, result.err)
			}
		}
	}
}

func verifyJobInputs(jobDir string, opt ApplyOptions, identity SequenceIdentity) error {
	fonts := filepath.Join(jobDir, "fonts")
	stat, err := os.Lstat(fonts)
	if err != nil {
		return err
	}
	if !stat.IsDir() {
		return fmt.Errorf("invalid resume job fonts directory")
	}
	files := []struct{ path, hash string }{
		{filepath.Join(jobDir, "out", opt.Artifacts.DataName), identity.RunbookSHA256},
		{filepath.Join(jobDir, "out", opt.Artifacts.ScriptName), identity.ScriptSHA256},
		{filepath.Join(jobDir, "base.blend"), identity.PackSHA256},
		{filepath.Join(fonts, "DejaVuSans.ttf"), identity.FontSHA256},
	}
	// Only catalogue environments are copied to the job. For external worlds,
	// resolution verifies the current library and Blender verifies packed bytes.
	if identity.WorldHDRISHA256 != "" && identity.Workload.WorldHDRI != nil && identity.Workload.WorldHDRI.ResourceUUID == "" {
		files = append(files, struct{ path, hash string }{filepath.Join(jobDir, resources.WorldHDRIFile), identity.WorldHDRISHA256})
	}
	for _, file := range files {
		actual, err := hashRegularFile(file.path)
		if err != nil {
			return err
		}
		if actual != file.hash {
			return fmt.Errorf("resume job input %s digest changed", filepath.Base(file.path))
		}
	}
	return nil
}
