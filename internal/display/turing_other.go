//go:build !linux

package display

import (
	"fmt"
	"image"

	"go.bug.st/serial"
)

func ShowFrame(port serial.Port, img image.Image) error {
	return fmt.Errorf("display serial not supported")
}
