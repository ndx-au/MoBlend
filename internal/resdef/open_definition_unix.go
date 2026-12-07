//go:build linux || darwin

package resdef

import (
	"os"
	"syscall"
)

func openDefinition(path string) (*os.File, error) {
	// Open without waiting for a writer if the path names a FIFO.
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
