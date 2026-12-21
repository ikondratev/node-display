package renderer

import (
	"image"
	"image/color"
	"time"
)

const (
	Width       = 480
	Height      = 320
	BlinkPeriod = 250 * time.Millisecond
)

var (
	Background = color.RGBA{R: 0x0B, G: 0x10, B: 0x20, A: 0xFF}
	Primary    = color.RGBA{R: 0xE6, G: 0xF2, B: 0xFF, A: 0xFF}
	Accent     = color.RGBA{R: 0x5B, G: 0x8C, B: 0xFF, A: 0xFF}
	Muted      = color.RGBA{R: 0x3A, G: 0x46, B: 0x66, A: 0xFF}
	Live       = color.RGBA{R: 0x83, G: 0xF5, B: 0x8A, A: 0xFF}
	LiveDim    = color.RGBA{R: 0x34, G: 0x48, B: 0x3B, A: 0xFF}
)

func NewFrame() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			img.SetRGBA(x, y, Background)
		}
	}
	return img
}
