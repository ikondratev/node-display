package renderer

import (
	"errors"
	"fmt"
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/ikondratev/node-display/internal/model"
)

func Render(snapshot model.Snapshot) (img *image.RGBA, err error) {
	body, err := newFace(16)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, body.Close())
	}()

	big, err := newFace(28)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, big.Close())
	}()

	dotColor := Live
	blinkStep := BlinkPeriod.Milliseconds()
	if (snapshot.CollectedAt.UnixMilli()/blinkStep)%2 == 1 {
		dotColor = LiveDim
	}

	img = NewFrame()
	drawText(img, body, 16, 28, Accent, snapshot.Hostname)
	drawCircle(img, 376, 22, 5, dotColor)
	drawText(img, body, 390, 28, Accent, "READY")
	drawHLine(img, 16, 464, 42, Muted)
	drawText(img, body, 16, 84, Primary, "CPU")

	drawText(img, big, 70, 88, Accent, formatPercent(snapshot.CPU.Usage))
	drawText(img, big, 380, 88, Accent, formatTemp(snapshot.CPUTemperature))
	drawText(img, body, 16, 130, Primary, snapshot.CPU.Model)
	drawText(img, body, 16, 156, Primary, fmt.Sprintf("cores %d   threads %d", snapshot.CPU.PhysicalCores, snapshot.CPU.LogicalCPUs))
	drawText(img, body, 16, 182, Primary, formatPerCPU(snapshot.CPU.PerCPU))

	drawText(img, body, 16, 208, Primary, fmt.Sprintf("load %s  %s  %s",
		formatLoad(snapshot.CPU.Load1),
		formatLoad(snapshot.CPU.Load5),
		formatLoad(snapshot.CPU.Load15),
	))

	drawHLine(img, 16, 464, 228, Muted)
	drawText(img, body, 16, 260, Muted, "RAM  n/a")
	drawText(img, body, 16, 286, Muted, "NET  n/a")

	return img, nil
}

func newFace(size float64) (font.Face, error) {
	f, err := opentype.Parse(gomono.TTF)
	if err != nil {
		return nil, err
	}

	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

func formatPercent(g model.Gauge[model.Percent]) string {
	if !g.HasValue() {
		return "n/a"
	}

	return fmt.Sprintf("%.0f%%", g.Value)
}
func formatLoad(g model.Gauge[float64]) string {
	if !g.HasValue() {
		return "n/a"
	}

	return fmt.Sprintf("%.2f", g.Value)
}
func formatTemp(g model.Gauge[model.Celsius]) string {
	if !g.HasValue() {
		return "n/a"
	}

	return fmt.Sprintf("%.0fC", g.Value)
}

func formatPerCPU(values []model.Gauge[model.Percent]) string {
	if len(values) == 0 {
		return "per-cpu n/a"
	}

	out := ""
	for i, g := range values {
		if i > 0 {
			out += "  "
		}
		out += fmt.Sprintf("cpu%d %s", i, formatPercent(g))
	}

	return out
}

func drawText(img *image.RGBA, face font.Face, x, y int, clr color.Color, text string) {
	drawer := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(clr),
		Face: face,
		Dot:  fixed.P(x, y),
	}

	drawer.DrawString(text)
}

func drawHLine(img *image.RGBA, x0, x1, y int, clr color.RGBA) {
	for x := x0; x <= x1; x++ {
		img.SetRGBA(x, y, clr)
	}
}

func drawCircle(img *image.RGBA, cx, cy, r int, clr color.RGBA) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				img.SetRGBA(cx+dx, cy+dy, clr)
			}
		}
	}
}
