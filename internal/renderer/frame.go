package renderer

import (
	"image"
	"image/color"
)

const (
	Width  = 480
	Height = 320
)

var Background = color.RGBA{R: 0xFF, G: 0x00, B: 0x00, A: 0xFF}

func NewFrame() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			img.SetRGBA(x, y, Background)
		}
	}
	return img
}
