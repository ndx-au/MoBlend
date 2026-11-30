package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const exportReceiptSuffix = ".moblend-export.json"

// ExportReceipt binds a published movie to the completed job and exact frame
// inventory used for encoding. A receipt alone cannot establish publication.
type ExportReceipt struct {
	Version        int    `json:"version"`
	JobDir         string `json:"job_dir"`
	Movie          string `json:"movie"`
	MovieSHA256    string `json:"movie_sha256"`
	IdentitySHA256 string `json:"sequence_identity_sha256"`
	FramesSHA256   string `json:"frame_inventory_sha256"`
	Frames         int    `json:"frame_count"`
	FrameStart     int    `json:"frame_start"`
	FPS            int    `json:"fps"`
	Resolution     [2]int `json:"resolution"`
	Codec          string `json:"codec"`
	PixelFormat    string `json:"pixel_format"`
}

type ExportResult struct {
	ExportReceipt
	Receipt string `json:"receipt"`
}

func readCompletedSequence(job string) (SequenceProgress, error) {
	progress, err := ReadSequenceProgress(job)
	if err != nil {
		return progress, fmt.Errorf("read sequence progress: %w", err)
	}
	var manifest struct {
		Status   string `json:"status"`
		Mode     string `json:"mode"`
		Settings struct {
			Resolution [2]int `json:"resolution"`
			FPS        int    `json:"fps"`
			FrameStart int    `json:"frame_start"`
			FrameEnd   int    `json:"frame_end"`
		} `json:"settings"`
		Outputs struct {
			FrameCount int    `json:"frame_count"`
			Progress   string `json:"progress"`
			FramesDir  string `json:"frames_dir"`
			Identity   string `json:"sequence_identity_sha256"`
		} `json:"outputs"`
	}
	if err := readRegularJSON(filepath.Join(job, "out", "manifest.json"), &manifest); err != nil {
		return progress, fmt.Errorf("read completed render manifest: %w", err)
	}
	work := progress.Identity.Workload
	want := work.FrameEnd - work.FrameStart + 1
	if manifest.Status != "complete" || manifest.Mode != "render" ||
		manifest.Settings.Resolution != work.Resolution || manifest.Settings.FPS != work.FPS ||
		manifest.Settings.FrameStart != work.FrameStart || manifest.Settings.FrameEnd != work.FrameEnd ||
		manifest.Outputs.Identity != progress.IdentitySHA256 || manifest.Outputs.Progress != sequenceProgressName ||
		manifest.Outputs.FramesDir != "frames" || want <= 0 || work.FPS <= 0 ||
		manifest.Outputs.FrameCount != want || len(progress.Frames) != want {
		return progress, fmt.Errorf("render manifest and complete frame inventory do not agree")
	}
	for i, record := range progress.Frames {
		if record.Frame != work.FrameStart+i {
			return progress, fmt.Errorf("render frame inventory is not contiguous")
		}
	}
	return progress, nil
}

func exportMetadata(job, movie string, progress SequenceProgress) (ExportReceipt, error) {
	inventory, err := json.Marshal(progress.Frames)
	if err != nil {
		return ExportReceipt{}, err
	}
	work := progress.Identity.Workload
	return ExportReceipt{
		Version: 1, JobDir: job, Movie: movie,
		IdentitySHA256: progress.IdentitySHA256, FramesSHA256: hashBytes(inventory),
		Frames: len(progress.Frames), FrameStart: work.FrameStart,
		FPS: work.FPS, Resolution: work.Resolution, Codec: "h264", PixelFormat: "yuv420p",
	}, nil
}

func readExportReceipt(job, movie string, progress SequenceProgress) (ExportReceipt, error) {
	var receipt ExportReceipt
	if _, err := realPath(movie); err != nil {
		return receipt, err
	}
	if err := readRegularJSON(movie+exportReceiptSuffix, &receipt); err != nil {
		return receipt, err
	}
	want, err := exportMetadata(job, movie, progress)
	if err != nil {
		return receipt, err
	}
	digest, err := hashRegularFile(movie)
	if err != nil {
		return receipt, err
	}
	want.MovieSHA256 = digest
	if receipt != want {
		return receipt, fmt.Errorf("movie and verified export receipt do not match this render job")
	}
	return receipt, nil
}

// ExportVideo encodes a completed job without altering its frames.
func ExportVideo(ctx context.Context, job, movie string) (ExportResult, error) {
	job, err := filepath.Abs(job)
	if err != nil {
		return ExportResult{}, err
	}
	movie, err = filepath.Abs(movie)
	if err != nil {
		return ExportResult{}, err
	}
	if !strings.EqualFold(filepath.Ext(movie), ".mp4") {
		return ExportResult{}, fmt.Errorf("export destination needs an .mp4 filename")
	}
	if _, err := realPath(filepath.Join(job, "out", "frames")); err != nil {
		return ExportResult{}, err
	}
	if within(filepath.Join(job, "out", "frames"), movie) {
		return ExportResult{}, fmt.Errorf("export destination must be outside the job frame directory")
	}
	if _, err := realPath(filepath.Dir(movie)); err != nil {
		return ExportResult{}, fmt.Errorf("open export destination directory: %w", err)
	}
	if err := checkJobFolders(job); err != nil {
		return ExportResult{}, err
	}
	lock, err := LockJob(job)
	if err != nil {
		return ExportResult{}, err
	}
	defer lock.Close()

	progress, err := readCompletedSequence(job)
	if err != nil {
		return ExportResult{}, err
	}
	if _, err := os.Lstat(movie); err == nil {
		receipt, verifyErr := readExportReceipt(job, movie, progress)
		if verifyErr == nil {
			return ExportResult{receipt, movie + exportReceiptSuffix}, nil
		}
		return ExportResult{}, fmt.Errorf("destination already exists without a matching verified receipt: %s", movie)
	} else if !os.IsNotExist(err) {
		return ExportResult{}, err
	}
	receipt, err := exportMetadata(job, movie, progress)
	if err != nil {
		return ExportResult{}, err
	}
	if receipt.Resolution[0] <= 0 || receipt.Resolution[1] <= 0 ||
		receipt.Resolution[0]%2 != 0 || receipt.Resolution[1]%2 != 0 {
		return ExportResult{}, fmt.Errorf("H.264 yuv420p needs positive even dimensions; render again at an even width and height")
	}
	ffmpeg, err := mediaTool("ffmpeg")
	if err != nil {
		return ExportResult{}, err
	}
	ffprobe, err := mediaTool("ffprobe")
	if err != nil {
		return ExportResult{}, err
	}
	for _, frame := range progress.Frames {
		if err := CheckSequenceFrame(job, frame); err != nil {
			return ExportResult{}, fmt.Errorf("frame %d cannot be exported; resume rendering to restore it: %w", frame.Frame, err)
		}
	}
	candidate, err := os.CreateTemp(filepath.Dir(movie), ".moblend-video-*.mp4")
	if err != nil {
		return ExportResult{}, err
	}
	defer os.Remove(candidate.Name())
	if err := candidate.Close(); err != nil {
		return ExportResult{}, err
	}
	_, err = runMedia(ctx, filepath.Join(job, "out", "frames"), ffmpeg,
		"-nostdin", "-hide_banner", "-v", "error", "-xerror", "-y",
		"-framerate", strconv.Itoa(receipt.FPS), "-start_number", strconv.Itoa(receipt.FrameStart),
		"-start_number_range", "1", "-i", "frame_%04d.png", "-frames:v", strconv.Itoa(receipt.Frames),
		"-map", "0:v:0", "-an", "-c:v", "libx264", "-threads", "4", "-pix_fmt", "yuv420p",
		"-movflags", "+faststart", "-f", "mp4", candidate.Name())
	if err != nil {
		return ExportResult{}, fmt.Errorf("encode H.264 (FFmpeg with libx264 required): %w", err)
	}
	for _, frame := range progress.Frames {
		digest, err := hashRegularFile(filepath.Join(job, "out", "frames", frame.File))
		if err != nil || digest != frame.SHA256 {
			return ExportResult{}, fmt.Errorf("frame %d changed during export; resume rendering before retry", frame.Frame)
		}
	}
	if err := verifyVideo(ctx, ffmpeg, ffprobe, candidate.Name(), receipt); err != nil {
		return ExportResult{}, err
	}
	file, err := openRegular(candidate.Name())
	if err != nil {
		return ExportResult{}, err
	}
	receipt.MovieSHA256, err = hashReader(file)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return ExportResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return ExportResult{}, err
	}

	// Publishing the movie is the commit point. A stopped operation may leave
	// its receipt alone. A retry with identical encoded bytes can finish it.
	receiptPath := movie + exportReceiptSuffix
	if err := publishExportReceipt(receiptPath, receipt); err != nil {
		return ExportResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return ExportResult{}, err
	}
	if err := os.Link(candidate.Name(), movie); err != nil {
		return ExportResult{}, fmt.Errorf("publish movie without replacing destination: %w", err)
	}
	if err := syncDir(filepath.Dir(movie)); err != nil {
		return ExportResult{}, err
	}
	return ExportResult{receipt, receiptPath}, nil
}

func publishExportReceipt(path string, receipt ExportReceipt) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".moblend-export-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(receipt)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Link(tmp.Name(), path); err != nil {
		var prior ExportReceipt
		if readErr := readRegularJSON(path, &prior); readErr != nil || prior != receipt {
			return fmt.Errorf("publish export receipt; use a new destination or inspect its existing receipt: %w", err)
		}
	}
	return syncDir(filepath.Dir(path))
}

func mediaTool(tool string) (string, error) {
	path, err := exec.LookPath(tool)
	if err != nil {
		return "", fmt.Errorf("install %s and make it available on PATH: %w", tool, err)
	}
	return filepath.Abs(path)
}

func runMedia(ctx context.Context, dir, tool string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = dir
	var diagnostic boundedLog
	cmd.Stderr = &diagnostic
	output, err := cmd.Output()
	if err != nil {
		log, _ := diagnostic.snapshot()
		return nil, fmt.Errorf("%s: %w: %s", filepath.Base(tool), err, strings.TrimSpace(log))
	}
	return output, nil
}

type movieProbe struct {
	Format struct {
		Name string `json:"format_name"`
	} `json:"format"`
	Streams []struct {
		Codec       string `json:"codec_name"`
		Type        string `json:"codec_type"`
		Width       int    `json:"width"`
		Height      int    `json:"height"`
		PixelFormat string `json:"pix_fmt"`
		Rate        string `json:"r_frame_rate"`
		AverageRate string `json:"avg_frame_rate"`
		TimeBase    string `json:"time_base"`
		Duration    int64  `json:"duration_ts"`
	} `json:"streams"`
	Frames []struct {
		Timestamp *int64 `json:"best_effort_timestamp"`
	} `json:"frames"`
}

func verifyVideo(ctx context.Context, ffmpeg, ffprobe, file string, receipt ExportReceipt) error {
	// Strict full decode fails on corrupt or truncated candidates even if
	// their container headers still advertise the expected duration.
	decoded, err := runMedia(ctx, "", ffmpeg, "-nostdin", "-hide_banner", "-v", "error", "-xerror",
		"-err_detect", "explode", "-i", file, "-map", "0:v:0", "-fps_mode", "passthrough",
		"-progress", "pipe:1", "-f", "null", "-")
	if err != nil {
		return fmt.Errorf("verify movie full decode: %w", err)
	}
	count := -1
	for _, line := range bytes.Split(decoded, []byte("\n")) {
		if v, ok := strings.CutPrefix(string(line), "frame="); ok {
			count, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	if count != receipt.Frames {
		return fmt.Errorf("verified decode has %d frames, expected %d", count, receipt.Frames)
	}

	raw, err := runMedia(ctx, "", ffprobe, "-v", "error", "-show_streams", "-show_frames", "-show_format",
		"-show_entries", "stream=codec_name,codec_type,width,height,pix_fmt,r_frame_rate,avg_frame_rate,time_base,duration_ts:frame=best_effort_timestamp:format=format_name",
		"-of", "json", file)
	if err != nil {
		return fmt.Errorf("verify movie metadata: %w", err)
	}
	var probe movieProbe
	if err := json.Unmarshal(raw, &probe); err != nil {
		return fmt.Errorf("read movie probe: %w", err)
	}
	if !strings.Contains(","+probe.Format.Name+",", ",mp4,") {
		return fmt.Errorf("movie is not in an MP4 container")
	}
	if len(probe.Streams) != 1 || len(probe.Frames) != receipt.Frames {
		return fmt.Errorf("movie must have one silent video stream and %d decoded frames", receipt.Frames)
	}
	stream := probe.Streams[0]
	rate := fmt.Sprintf("%d/1", receipt.FPS)
	if stream.Type != "video" || stream.Codec != receipt.Codec || stream.PixelFormat != receipt.PixelFormat ||
		([2]int{stream.Width, stream.Height}) != receipt.Resolution ||
		stream.Rate != rate || stream.AverageRate != rate {
		return fmt.Errorf("movie stream codec, raster, pixel format or cadence differs from export settings")
	}
	unit, scale, ok := strings.Cut(stream.TimeBase, "/")
	if !ok || unit != "1" {
		return fmt.Errorf("unexpected movie time base %q", stream.TimeBase)
	}
	ticks, err := strconv.ParseInt(scale, 10, 32)
	if err != nil || ticks <= 0 || ticks%int64(receipt.FPS) != 0 {
		return fmt.Errorf("unexpected movie time base %q", stream.TimeBase)
	}
	ticksPerFrame := ticks / int64(receipt.FPS)
	if stream.Duration != ticksPerFrame*int64(receipt.Frames) {
		return fmt.Errorf("movie stream duration differs from export settings")
	}
	for i, frame := range probe.Frames {
		if frame.Timestamp == nil || *frame.Timestamp != int64(i)*ticksPerFrame {
			return fmt.Errorf("movie cadence differs from export settings at decoded frame %d", i)
		}
	}
	return nil
}
