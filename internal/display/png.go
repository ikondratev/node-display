package display

import (
	"image"
	"image/png"
	"os"
)

func WritePNG(path string, img image.Image) error {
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
