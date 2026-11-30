//go:build !linux

package runner

import (
	"fmt"
	"os"
)

func allocation(_ os.FileInfo) (fileAllocation, error) {
	return fileAllocation{}, fmt.Errorf("allocated storage accounting requires Linux")
}

func openPruneFrame(_ *os.Root, _ string) (*os.File, error) {
	return nil, fmt.Errorf("scoped frame pruning requires Linux")
}
