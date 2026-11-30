//go:build linux

package runner

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ndx-au/MoBlend/internal/spec"
)

func createDeliveryJob(t *testing.T, project string) string {
	t.Helper()
	job := filepath.Join(project, "jobs %", "moblend-job")
	out := filepath.Join(job, "out")
	frameDir := filepath.Join(out, "frames")
	if err := os.MkdirAll(frameDir, 0o755); err != nil {
		t.Fatal(err)
	}
	scene := spec.Scene{FrameStart: 0, FrameEnd: 2, FPS: 24, Resolution: [2]int{32, 32}, Samples: 1}
	settings := renderSettings{Engine: spec.EngineCycles, Samples: 1, Device: "CPU"}
	progress := SequenceProgress{Version: 1, Identity: SequenceIdentity{Workload: scene}, Effective: &settings}
	var err error
	progress.IdentitySHA256, err = progress.identityHash()
	if err != nil {
		t.Fatal(err)
	}
	for frame := scene.FrameStart; frame <= scene.FrameEnd; frame++ {
		path := filepath.Join(frameDir, frameName(frame))
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		pixels := image.NewRGBA(image.Rect(0, 0, 32, 32))
		for y := range 32 {
			for x := range 32 {
				pixels.SetRGBA(x, y, color.RGBA{R: uint8((frame + 1) * 60), G: uint8(x * 6), A: 255})
			}
		}
		if err := png.Encode(file, pixels); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		record, err := recordFrame(path, frame, scene.Resolution)
		if err != nil {
			t.Fatal(err)
		}
		progress.Frames = append(progress.Frames, record)
	}
	if err := writeProgress(out, progress); err != nil {
		t.Fatal(err)
	}
	if err := WriteSuccessManifest(out, "render", DoctorReport{}, spec.Declaration{Scene: scene}, settings, map[string]any{
		"frame_count": 3, "frames_dir": "frames", "progress": sequenceProgressName,
		"sequence_identity_sha256": progress.IdentitySHA256,
	}); err != nil {
		t.Fatal(err)
	}
	return job
}

func TestDeliveryPruneScopeAndRetry(t *testing.T) {
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("optional media tool unavailable: %s", tool)
		}
	}
	encoders, err := exec.Command("ffmpeg", "-hide_banner", "-encoders").Output()
	if err != nil || !strings.Contains(string(encoders), " libx264 ") {
		t.Skip("optional FFmpeg libx264 encoder unavailable")
	}
	ctx := context.Background()
	project := t.TempDir()
	job := createDeliveryJob(t, project)
	movie := filepath.Join(project, "film % 1.mp4")
	result, err := ExportVideo(ctx, job, movie)
	if err != nil || result.Frames != 3 || result.FrameStart != 0 {
		t.Fatalf("zero-start export: %+v, %v", result, err)
	}
	retried, err := ExportVideo(ctx, job, movie)
	if err != nil || retried != result {
		t.Fatalf("completed retry: %+v, %v", retried, err)
	}

	scope := StorageOptions{Project: project, Output: job, Movie: movie, Job: job}
	plan, err := PlanPrune(scope)
	if err != nil || len(plan.Candidates) != 3 {
		t.Fatalf("plan: %+v, %v", plan, err)
	}
	if _, err := ApplyPrune(ctx, plan, "wrong approval"); err == nil {
		t.Fatal("an unrelated approval succeeded")
	}
	locked, err := LockJob(job)
	if err != nil {
		t.Fatal(err)
	}
	_, applyErr := ApplyPrune(ctx, plan, plan.ApprovalSHA256)
	locked.Close()
	if applyErr == nil {
		t.Fatal("an active job accepted pruning")
	}
	foreign := filepath.Join(t.TempDir(), "foreign.png")
	if err := os.WriteFile(foreign, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}
	symlink := plan.Candidates[0].Path
	if err := os.Remove(symlink); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, symlink); err != nil {
		t.Fatal(err)
	}
	hardlink := filepath.Join(project, "sibling frame.png")
	if err := os.Link(plan.Candidates[1].Path, hardlink); err != nil {
		t.Fatal(err)
	}

	applied, err := ApplyPrune(ctx, plan, plan.ApprovalSHA256)
	if err != nil || len(applied.Removed) != 1 || len(applied.Retained) != 2 ||
		applied.Removed[0] != plan.Candidates[2].Path || applied.Storage.VerifiedFrames != 1 {
		t.Fatalf("scoped partial prune: %+v, %v", applied, err)
	}
	if _, err := os.Readlink(symlink); err != nil {
		t.Fatalf("unrelated symlink removed: %v", err)
	}
	if got, err := os.ReadFile(foreign); err != nil || string(got) != "keep me" {
		t.Fatalf("unrelated target changed: %q, %v", got, err)
	}
	if err := os.Remove(hardlink); err != nil {
		t.Fatal(err)
	}
	again, err := ApplyPrune(ctx, plan, plan.ApprovalSHA256)
	if err != nil || len(again.AlreadyUnavailable) != 1 || len(again.Removed) != 1 ||
		again.Removed[0] != plan.Candidates[1].Path || again.Storage.VerifiedFrames != 0 {
		t.Fatalf("retry: %+v, %v", again, err)
	}
	if _, err := ExportVideo(ctx, job, filepath.Join(project, "new.mp4")); err == nil {
		t.Fatal("export of a pruned sequence succeeded before restoring its frames")
	}
	if movieHash, err := hashRegularFile(movie); err != nil || movieHash != result.MovieSHA256 {
		t.Fatalf("verified movie changed: %s, %v", movieHash, err)
	}
}
