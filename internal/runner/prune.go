package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type PruneCandidate struct {
	Path   string `json:"path"`
	Frame  int    `json:"frame"`
	SHA256 string `json:"sha256"`
	fileAllocation
}

type PrunePlan struct {
	Version        int              `json:"version"`
	Scope          StorageOptions   `json:"scope"`
	MovieSHA256    string           `json:"movie_sha256,omitempty"`
	IdentitySHA256 string           `json:"sequence_identity_sha256,omitempty"`
	FramesSHA256   string           `json:"frame_inventory_sha256,omitempty"`
	FrameDirectory fileIdentity     `json:"frame_directory_identity"`
	Candidates     []PruneCandidate `json:"candidates"`
	Reclaimable    int64            `json:"estimated_reclaimable_bytes"`
	Effect         string           `json:"effect"`
	ApprovalSHA256 string           `json:"approval_sha256,omitempty"`
}

type PruneResult struct {
	Storage                  StorageReport     `json:"storage"`
	Removed                  []string          `json:"removed"`
	AlreadyUnavailable       []string          `json:"already_unavailable"`
	Retained                 []StorageOmission `json:"retained"`
	RecoveredAllocationBytes int64             `json:"removed_file_allocated_bytes"`
	ProjectAllocationDelta   int64             `json:"project_allocated_bytes_recovered"`
	Interrupted              bool              `json:"interrupted"`
}

func (plan PrunePlan) digest() (string, error) {
	plan.ApprovalSHA256 = ""
	raw, err := json.Marshal(plan)
	if err != nil {
		return "", err
	}
	return hashBytes(raw), nil
}

func openFrameDirectory(job string) (*os.Root, fileIdentity, error) {
	frames := filepath.Join(job, "out", "frames")
	stat, err := realPath(frames)
	if err != nil {
		return nil, fileIdentity{}, err
	}
	if !stat.IsDir() {
		return nil, fileIdentity{}, fmt.Errorf("expected a real frame directory at %s", frames)
	}
	root, err := os.OpenRoot(frames)
	if err != nil {
		return nil, fileIdentity{}, err
	}
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(stat, opened) {
		root.Close()
		return nil, fileIdentity{}, fmt.Errorf("frame directory changed while opening: %s", frames)
	}
	size, err := allocation(opened)
	if err != nil {
		root.Close()
		return nil, fileIdentity{}, err
	}
	return root, size.fileIdentity, nil
}

func snapshotCandidate(root *os.Root, record FrameRecord) (PruneCandidate, error) {
	var candidate PruneCandidate
	if record.File != frameName(record.Frame) {
		return candidate, fmt.Errorf("invalid frame path")
	}
	stat, err := root.Lstat(record.File)
	if err != nil {
		return candidate, err
	}
	if !stat.Mode().IsRegular() {
		return candidate, fmt.Errorf("frame path is not a regular file")
	}
	size, err := allocation(stat)
	if err != nil {
		return candidate, err
	}
	if size.Links != 1 {
		return candidate, fmt.Errorf("frame shares its allocation with another path")
	}
	file, err := openPruneFrame(root, record.File)
	if err != nil {
		return candidate, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(stat, opened) {
		return candidate, fmt.Errorf("frame changed while opening")
	}
	digest, err := hashReader(file)
	if err != nil || digest != record.SHA256 {
		return candidate, fmt.Errorf("frame digest differs from the render record")
	}
	current, err := root.Lstat(record.File)
	if err != nil || !os.SameFile(stat, current) || !current.Mode().IsRegular() {
		return candidate, fmt.Errorf("frame path changed during verification")
	}
	currentSize, err := allocation(current)
	if err != nil || currentSize != size || !current.ModTime().Equal(stat.ModTime()) {
		return candidate, fmt.Errorf("frame file changed during verification")
	}
	return PruneCandidate{
		Path: filepath.Join(root.Name(), record.File), Frame: record.Frame,
		SHA256: digest, fileAllocation: size,
	}, nil
}

// PlanPrune is read-only. Approval is tied to the exact plan bytes represented
// by its canonical JSON fields, including each path, digest and inode.
func PlanPrune(options StorageOptions) (PrunePlan, error) {
	options, err := absoluteStorage(options)
	if err != nil {
		return PrunePlan{}, err
	}
	plan := PrunePlan{Version: 1, Scope: options, Candidates: []PruneCandidate{},
		Effect: "No verified intermediates are eligible. Keep the frames for future edits."}
	if options.Job == "" {
		return plan, nil
	}
	report, err := MeasureStorage(options)
	if err != nil {
		return plan, err
	}
	if report.Provenance != "verified_export" {
		return plan, nil
	}
	root, directory, err := openFrameDirectory(options.Job)
	if err != nil {
		return plan, err
	}
	defer root.Close()
	progress, err := readCompletedSequence(options.Job)
	if err != nil {
		return plan, err
	}
	receipt, err := readExportReceipt(options.Job, options.Movie, progress)
	if err != nil {
		return plan, err
	}
	plan.MovieSHA256 = receipt.MovieSHA256
	plan.IdentitySHA256 = receipt.IdentitySHA256
	plan.FramesSHA256 = receipt.FramesSHA256
	plan.FrameDirectory = directory
	for _, frame := range progress.Frames {
		candidate, err := snapshotCandidate(root, frame)
		if err == nil && inRoots(report.MeasuredRoots, candidate.Path) {
			plan.Candidates = append(plan.Candidates, candidate)
			plan.Reclaimable += candidate.Bytes
		}
	}
	if len(plan.Candidates) > 0 {
		plan.Effect = "Deleted frames must be rendered again before reuse in a segment edit or a fresh export."
		plan.ApprovalSHA256, err = plan.digest()
	}
	return plan, err
}

// ApplyPrune uses the shared job lock and never adds paths to an approved plan.
func ApplyPrune(ctx context.Context, plan PrunePlan, approval string) (PruneResult, error) {
	result := PruneResult{Removed: []string{}, AlreadyUnavailable: []string{}, Retained: []StorageOmission{}}
	digest, err := plan.digest()
	if err != nil || plan.Version != 1 || len(plan.Candidates) == 0 ||
		approval != digest || plan.ApprovalSHA256 != digest {
		return result, fmt.Errorf("prune requires approval of this exact nonempty plan")
	}
	scope, err := absoluteStorage(plan.Scope)
	if err != nil || scope != plan.Scope || scope.Job == "" {
		return result, fmt.Errorf("invalid prune scope")
	}
	if _, err := realPath(filepath.Join(scope.Job, "out", "frames")); err != nil {
		return result, err
	}
	lock, err := LockJob(scope.Job)
	if err != nil {
		return result, err
	}
	defer lock.Close()
	root, directory, err := openFrameDirectory(scope.Job)
	if err != nil {
		return result, err
	}
	defer root.Close()
	if directory != plan.FrameDirectory {
		return result, fmt.Errorf("prune frame directory changed since planning")
	}
	progress, err := readCompletedSequence(scope.Job)
	if err != nil {
		return result, err
	}
	receipt, err := readExportReceipt(scope.Job, scope.Movie, progress)
	if err != nil {
		return result, fmt.Errorf("cannot verify movie and receipt for prune: %w", err)
	}
	if receipt.MovieSHA256 != plan.MovieSHA256 || receipt.IdentitySHA256 != plan.IdentitySHA256 ||
		receipt.FramesSHA256 != plan.FramesSHA256 {
		return result, fmt.Errorf("movie, receipt or frame inventory changed since planning")
	}
	before, err := MeasureStorage(scope)
	if err != nil {
		return result, err
	}
	records := make(map[int]FrameRecord, len(progress.Frames))
	for _, frame := range progress.Frames {
		records[frame.Frame] = frame
	}
	seen := make(map[int]bool, len(plan.Candidates))
	for _, candidate := range plan.Candidates {
		record, known := records[candidate.Frame]
		if !known || seen[candidate.Frame] || record.SHA256 != candidate.SHA256 ||
			candidate.Path != filepath.Join(root.Name(), record.File) ||
			!inRoots(before.MeasuredRoots, candidate.Path) {
			return result, fmt.Errorf("prune plan contains an invalid, duplicate or out-of-scope frame path")
		}
		seen[candidate.Frame] = true
	}
	// The frame directory handle anchors each removal to this job, and the
	// completion lock keeps cooperating render/export operations off it.
	for _, approved := range plan.Candidates {
		if ctx.Err() != nil {
			result.Interrupted = true
			break
		}
		record := records[approved.Frame]
		current, err := snapshotCandidate(root, record)
		if os.IsNotExist(err) {
			result.AlreadyUnavailable = append(result.AlreadyUnavailable, approved.Path)
			continue
		}
		if err != nil || current != approved {
			reason := "file identity or allocation changed since planning"
			if err != nil {
				reason = err.Error()
			}
			result.Retained = append(result.Retained, StorageOmission{approved.Path, reason})
			continue
		}
		if err := root.Remove(record.File); err != nil {
			result.Retained = append(result.Retained, StorageOmission{approved.Path, err.Error()})
			continue
		}
		result.Removed = append(result.Removed, approved.Path)
		result.RecoveredAllocationBytes += approved.Bytes
	}
	final, err := MeasureStorage(scope)
	result.Storage = final
	result.ProjectAllocationDelta = before.ProjectBytes - final.ProjectBytes
	return result, err
}
