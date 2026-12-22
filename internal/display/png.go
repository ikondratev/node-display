package display

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
)

func WritePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	encErr := png.Encode(f, img)
	closeErr := f.Close()

	if encErr != nil {
		return encErr
	}

	return closeErr
}
