package runner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type fileIdentity struct {
	Device uint64 `json:"device"`
	Inode  uint64 `json:"inode"`
}

type fileAllocation struct {
	fileIdentity
	Bytes int64  `json:"allocated_bytes"`
	Links uint64 `json:"link_count"`
}

type StorageOptions struct {
	Project string `json:"project_root"`
	Output  string `json:"output_root,omitempty"`
	Movie   string `json:"movie"`
	Job     string `json:"job,omitempty"`
	Frames  string `json:"frames_dir,omitempty"`
}

type StorageOmission struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type StorageReport struct {
	StorageOptions
	MeasuredRoots     []string          `json:"measured_roots"`
	ProjectBytes      int64             `json:"project_allocated_bytes"`
	MovieBytes        int64             `json:"movie_allocated_bytes"`
	IntermediateCount int               `json:"intermediate_frame_count"`
	IntermediateBytes int64             `json:"intermediate_allocated_bytes"`
	ReclaimableBytes  int64             `json:"estimated_reclaimable_bytes"`
	ExpectedFrames    int               `json:"expected_frames,omitempty"`
	VerifiedFrames    int               `json:"verified_frames"`
	Provenance        string            `json:"frame_provenance"`
	Omissions         []StorageOmission `json:"unmeasured"`
}

func absoluteStorage(opts StorageOptions) (StorageOptions, error) {
	if opts.Project == "" || opts.Movie == "" {
		return opts, fmt.Errorf("provide the project root and movie path")
	}
	if opts.Job != "" && opts.Frames != "" {
		return opts, fmt.Errorf("provide --job or --frames-dir")
	}
	for _, path := range []*string{&opts.Project, &opts.Output, &opts.Movie, &opts.Job, &opts.Frames} {
		if *path != "" {
			absolute, err := filepath.Abs(*path)
			if err != nil {
				return opts, err
			}
			*path = absolute
		}
	}
	return opts, nil
}

// realPath rejects symlinks in the requested path, including its ancestors.
func realPath(path string) (os.FileInfo, error) {
	parent := filepath.Dir(path)
	if parent != path {
		ancestor, err := realPath(parent)
		if err != nil {
			return nil, err
		}
		if !ancestor.IsDir() {
			return nil, fmt.Errorf("%s is not a real directory", parent)
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("symlinks are excluded: %s", path)
	}
	return info, nil
}

func within(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

type inventory struct {
	seen map[fileIdentity]bool
}

func (i inventory) add(info os.FileInfo) (int64, error) {
	size, err := allocation(info)
	if err != nil || i.seen[size.fileIdentity] {
		return 0, err
	}
	i.seen[size.fileIdentity] = true
	return size.Bytes, nil
}

func newInventory() inventory {
	return inventory{seen: map[fileIdentity]bool{}}
}

// MeasureStorage reads allocated blocks. Read errors are reported with their
// paths so callers can distinguish partial measurement from zero usage.
func MeasureStorage(options StorageOptions) (StorageReport, error) {
	options, err := absoluteStorage(options)
	if err != nil {
		return StorageReport{}, err
	}
	report := StorageReport{StorageOptions: options, MeasuredRoots: []string{},
		Omissions: []StorageOmission{}, Provenance: "unverified"}
	omit := func(path, reason string) {
		report.Omissions = append(report.Omissions, StorageOmission{path, reason})
	}
	project := newInventory()
	for _, root := range []string{options.Project, options.Output} {
		if root == "" || root == options.Project && len(report.MeasuredRoots) > 0 {
			continue
		}
		info, err := realPath(root)
		if err != nil || !info.IsDir() {
			omit(root, fmt.Sprintf("root cannot be measured: %v", err))
			continue
		}
		report.MeasuredRoots = append(report.MeasuredRoots, root)
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				omit(path, walkErr.Error())
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				omit(path, err.Error())
				return nil
			}
			if info.Mode()&os.ModeSymlink != 0 {
				omit(path, "symlink target excluded")
			}
			bytes, err := project.add(info)
			report.ProjectBytes += bytes
			return err
		})
		if err != nil {
			return report, err
		}
	}
	movie, err := realPath(options.Movie)
	if err != nil || !movie.Mode().IsRegular() {
		omit(options.Movie, fmt.Sprintf("movie cannot be measured as a regular file: %v", err))
	} else {
		size, statErr := allocation(movie)
		if statErr != nil {
			return report, statErr
		}
		report.MovieBytes = size.Bytes
		if !inRoots(report.MeasuredRoots, options.Movie) {
			omit(options.Movie, "movie measured separately outside the project roots")
		}
	}
	framesDir := options.Frames
	var verified map[string]FrameRecord
	if options.Job != "" {
		framesDir = filepath.Join(options.Job, "out", "frames")
		report.Frames = framesDir
		if _, err := realPath(framesDir); err == nil {
			progress, readErr := readCompletedSequence(options.Job)
			if readErr == nil {
				report.ExpectedFrames = len(progress.Frames)
				if _, err := readExportReceipt(options.Job, options.Movie, progress); err == nil &&
					movie != nil && movie.Mode().IsRegular() {
					report.Provenance = "verified_export"
					verified = make(map[string]FrameRecord, len(progress.Frames))
					for _, frame := range progress.Frames {
						verified[frame.File] = frame
					}
				}
			}
		}
	}
	if framesDir == "" {
		omit(options.Movie, "no intermediate frame directory supplied")
		return report, nil
	}
	if !inRoots(report.MeasuredRoots, framesDir) {
		omit(framesDir, "frames measured separately outside the project roots")
	}
	if info, err := realPath(framesDir); err != nil || !info.IsDir() {
		omit(framesDir, fmt.Sprintf("frame directory cannot be measured: %v", err))
		return report, nil
	}
	entries, err := os.ReadDir(framesDir)
	if err != nil {
		omit(framesDir, err.Error())
		return report, nil
	}
	frames := newInventory()
	for _, entry := range entries {
		record, known := verified[entry.Name()]
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".png") || verified != nil && !known {
			continue
		}
		path := filepath.Join(framesDir, entry.Name())
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			omit(path, fmt.Sprintf("frame excluded from allocation: %v", err))
			continue
		}
		bytes, err := frames.add(info)
		if err != nil {
			return report, err
		}
		report.IntermediateCount++
		report.IntermediateBytes += bytes
		if known {
			digest, err := hashRegularFile(path)
			if err != nil || digest != record.SHA256 {
				omit(path, "frame differs from its verified render record")
				continue
			}
			report.VerifiedFrames++
			size, err := allocation(info)
			if err != nil {
				return report, err
			}
			if size.Links == 1 && inRoots(report.MeasuredRoots, path) {
				report.ReclaimableBytes += size.Bytes
			}
		}
	}
	return report, nil
}

func inRoots(roots []string, path string) bool {
	for _, root := range roots {
		if within(root, path) {
			return true
		}
	}
	return false
}
