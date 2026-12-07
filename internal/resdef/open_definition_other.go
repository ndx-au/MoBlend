//go:build !linux && !darwin

package resdef

import "os"

func openDefinition(path string) (*os.File, error) { return os.Open(path) }
