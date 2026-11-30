//go:build linux

package runner

import (
	"fmt"
	"os"
	"syscall"
)

func allocation(info os.FileInfo) (fileAllocation, error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fileAllocation{}, fmt.Errorf("Linux allocation metadata unavailable")
	}
	return fileAllocation{fileIdentity{uint64(stat.Dev), stat.Ino}, stat.Blocks * 512, uint64(stat.Nlink)}, nil
}

func openPruneFrame(root *os.Root, name string) (*os.File, error) {
	return root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
