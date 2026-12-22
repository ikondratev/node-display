package renderer

import (
	"image"
	"image/color"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"
)

const (
	Width         = 480
	Height        = 320
	BlinkPeriod   = 250 * time.Millisecond
	backgroundDir = "internal/themes"
)

var (
	Background  = color.RGBA{R: 0x05, G: 0x05, B: 0x50, A: 0xFF}
	Primary     = color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	Secondary   = color.RGBA{R: 0xE8, G: 0xF0, B: 0xFF, A: 0xFF}
	Metric      = color.RGBA{R: 0x00, G: 0xE5, B: 0xD4, A: 0xFF}
	Divider     = color.RGBA{R: 0x00, G: 0xCC, B: 0xFF, A: 0xFF}
	TempValue   = color.RGBA{R: 0x69, G: 0xF0, B: 0xAE, A: 0xFF}
	RAMFill     = color.RGBA{R: 0xB3, G: 0x88, B: 0xFF, A: 0xFF}
	BarEmpty    = color.RGBA{R: 0x25, G: 0x25, B: 0x65, A: 0xFF}
	NetRX       = color.RGBA{R: 0x69, G: 0xF0, B: 0xAE, A: 0xFF}
	NetTX       = color.RGBA{R: 0xFF, G: 0xD5, B: 0x4F, A: 0xFF}
	Live        = color.RGBA{R: 0x39, G: 0xFF, B: 0x88, A: 0xFF}
	LiveDim     = color.RGBA{R: 0x1A, G: 0x4A, B: 0x32, A: 0xFF}
	Unavailable = color.RGBA{R: 0x84, G: 0x94, B: 0xA7, A: 0xFF}
	bgOnce      sync.Once
	bgImg       *image.RGBA
)

func NewFrame() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))

	if bg := loadBackground(); bg != nil {
		copy(img.Pix, bg.Pix)
		return img
	}

	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			img.SetRGBA(x, y, Background)
		}
	}

	return img
}

func loadBackground() *image.RGBA {
	bgOnce.Do(func() {
		entries, err := os.ReadDir(backgroundDir)
		if err != nil {
			return
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			if !strings.EqualFold(filepath.Ext(entry.Name()), ".png") {
				continue
			}

			f, err := os.Open(filepath.Join(backgroundDir, entry.Name()))
			if err != nil {
				continue
			}

			src, _, err := image.Decode(f)
			_ = f.Close()
			if err != nil {
				continue
			}

			dst := image.NewRGBA(image.Rect(0, 0, Width, Height))
			xdraw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Over, nil)
			bgImg = dst

			return
		}
	})

	return bgImg
}
