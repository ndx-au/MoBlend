package runner

import (
	"fmt"
	"image/png"
	"io"
	"os"
)

func openRegular(path string) (*os.File, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("expected regular file %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	stat, err := file.Stat()
	if err != nil || !os.SameFile(st, stat) {
		file.Close()
		return nil, fmt.Errorf("file %s changed while opening", path)
	}
	return file, nil
}

func validatePNG(path string, resolution [2]int) error {
	f, err := openRegular(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return decodePNG(f, resolution)
}

func decodePNG(f io.ReadSeeker, resolution [2]int) error {
	config, err := png.DecodeConfig(f)
	if err != nil {
		return fmt.Errorf("PNG header: %w", err)
	}
	if config.Width != resolution[0] || config.Height != resolution[1] {
		return fmt.Errorf("PNG dimensions %dx%d, want %dx%d", config.Width, config.Height, resolution[0], resolution[1])
	}
	if _, err = f.Seek(0, 0); err != nil {
		return err
	}
	if _, err = png.Decode(f); err != nil {
		return fmt.Errorf("PNG data: %w", err)
	}
	return nil
}
