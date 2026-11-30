//go:build linux || darwin

package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// LockJob holds the common render, resume, export and prune lock.
// Close the returned file to release it. Keep the lock file in the job.
func LockJob(jobDir string) (*os.File, error) {
	path := filepath.Join(jobDir, ".job.lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o600)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("invalid job lock %s", path)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("cannot lock job %s: %w", jobDir, err)
	}
	return file, nil
}
