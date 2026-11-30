//go:build !linux && !darwin

package runner

import (
	"fmt"
	"os"
)

func LockJob(jobDir string) (*os.File, error) {
	return nil, fmt.Errorf("sequence job locking is unsupported on this platform: %s", jobDir)
}
