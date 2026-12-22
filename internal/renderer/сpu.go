package renderer

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/ikondratev/node-display/internal/model"
)

func Render(snapshot model.Snapshot) (img *image.RGBA, err error) {
	small, err := newFace(14)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, small.Close())
	}()

	body, err := newFace(16)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, body.Close())
	}()

	big, err := newFace(26)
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
	// Header: 0-38
	drawText(img, body, 12, 26, Primary, snapshot.Hostname)
	status := "READY"
	drawTextRight(img, body, 468, 26, Primary, status)
	drawCircle(img, 468-textWidth(body, status)-12, 20, 5, dotColor)
	drawHLine(img, 12, 468, 38, Divider)
	// CPU: 38-138
	drawText(img, body, 12, 68, Secondary, "CPU")
	drawText(img, big, 62, 72, Metric, formatPercent(snapshot.CPU.Usage))
	cpuMeta := fmt.Sprintf("%s  %dC/%dT", shortCPUModel(snapshot.CPU.Model), snapshot.CPU.PhysicalCores, snapshot.CPU.LogicalCPUs)
	drawTextRight(img, small, 468, 68, Secondary, cpuMeta)
	drawPerCPU(img, small, snapshot.CPU.PerCPU, 92)
	drawText(img, small, 12, 122, Secondary, "LOAD")
	drawText(img, small, 70, 122, Metric, formatLoad(snapshot.CPU.Load1))
	drawText(img, small, 130, 122, Metric, formatLoad(snapshot.CPU.Load5))
	drawText(img, small, 190, 122, Metric, formatLoad(snapshot.CPU.Load15))
	drawHLine(img, 12, 468, 138, Divider)
	// Temperatures: 138-202
	drawTemperatures(img, small, snapshot.Temperatures)
	drawHLine(img, 12, 468, 202, Divider)
	// Memory: 202-244
	drawMemory(img, body, snapshot.Memory)
	drawHLine(img, 12, 468, 244, Divider)
	drawHLine(img, 12, 468, 244, Divider)
	// Network: 244-320
	drawNetwork(img, body, small, snapshot.Network)

	return img, nil
}

func shortCPUModel(modelName string) string {
	name := modelName
	for _, junk := range []string{"Intel(R) Core(TM) ", "Intel(R) ", " CPU", "(R)", "(TM)"} {
		name = strings.ReplaceAll(name, junk, "")
	}
	return strings.TrimSpace(name)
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
	if g.Value == model.Celsius(int(g.Value)) {
		return fmt.Sprintf("%.0fC", g.Value)
	}
	return fmt.Sprintf("%.1fC", g.Value)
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

func textWidth(face font.Face, text string) int {
	return font.MeasureString(face, text).Ceil()
}

func drawTextRight(img *image.RGBA, face font.Face, right, y int, clr color.Color, text string) {
	drawText(img, face, right-textWidth(face, text), y, clr, text)
}

func drawPerCPU(img *image.RGBA, face font.Face, values []model.Gauge[model.Percent], y int) {
	if len(values) == 0 {
		drawText(img, face, 12, y, Unavailable, "per-cpu n/a")
		return
	}
	colW := 456 / len(values)
	for i, g := range values {
		x := 12 + i*colW
		drawText(img, face, x, y, Secondary, fmt.Sprintf("cpu%d", i))
		drawText(img, face, x+42, y, Metric, formatPercent(g))
	}
}

func drawTempCell(img *image.RGBA, face font.Face, x, y int, label, value string) {
	drawText(img, face, x, y, Secondary, label)
	clr := TempValue
	if value == "n/a" {
		clr = Unavailable
	}
	drawText(img, face, x+58, y, clr, value)
}

func drawTemperatures(img *image.RGBA, face font.Face, temps []model.Temperature) {
	if len(temps) == 0 {
		drawTempCell(img, face, 12, 164, "PKG", "n/a")
		return
	}

	for i, temp := range temps {
		if i >= 6 {
			break
		}
		x := 12 + (i%3)*160
		y := 164 + (i/3)*26
		drawTempCell(img, face, x, y, temp.Label, formatTemp(temp.Value))
	}
}

func drawMemory(img *image.RGBA, face font.Face, mem model.Memory) {
	const y = 230
	drawText(img, face, 12, y, Secondary, "RAM")

	if !mem.Used.HasValue() || !mem.Total.HasValue() || !mem.Usage.HasValue() {
		drawText(img, face, 62, y, Unavailable, "n/a")
		return
	}

	const giB = 1024 * 1024 * 1024
	usedGiB := float64(mem.Used.Value) / giB
	totalGiB := float64(mem.Total.Value) / giB
	summary := fmt.Sprintf("%.1f/%.0f GiB", usedGiB, totalGiB)
	drawText(img, face, 62, y, Primary, summary)

	pctText := formatPercent(mem.Usage)
	drawTextRight(img, face, 468, y, RAMFill, pctText)

	barX := 62 + textWidth(face, summary) + 14
	barRight := 468 - textWidth(face, "100%") - 14
	if barRight > barX+30 {
		drawSegmentedBar(img, barX, y-11, barRight-barX, 12, float64(mem.Usage.Value), RAMFill)
	}
}

func drawSegmentedBar(img *image.RGBA, x, y, width, height int, percent float64, fill color.RGBA) {
	const (
		segments = 10
		gap      = 3
	)

	if percent < 0 {
		percent = 0
	}

	if percent > 100 {
		percent = 100
	}

	segW := (width - gap*(segments-1)) / segments
	if segW < 2 {
		return
	}

	filledUnits := percent / 100 * segments
	for i := 0; i < segments; i++ {
		sx := x + i*(segW+gap)
		fillRect(img, sx, y, segW, height, BarEmpty)

		part := filledUnits - float64(i)
		if part <= 0 {
			continue
		}
		if part > 1 {
			part = 1
		}
		fw := int(float64(segW) * part)
		if fw > 0 {
			fillRect(img, sx, y, fw, height, fill)
		}
	}
}

func fillRect(img *image.RGBA, x, y, w, h int, clr color.RGBA) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			img.SetRGBA(x+dx, y+dy, clr)
		}
	}
}

func drawNetwork(img *image.RGBA, body, small font.Face, netw model.Network) {
	drawText(img, body, 12, 274, Secondary, "NET")

	nameColor := Metric
	infoColor := Primary
	if netw.Interface == "" || !netw.LinkUp {
		nameColor = Unavailable
		infoColor = Unavailable
	}

	if netw.Interface == "" {
		drawText(img, body, 62, 274, Unavailable, "n/a")
	} else {
		drawText(img, body, 62, 274, nameColor, netw.Interface)
	}

	ip := netw.IPv4
	if ip == "" {
		ip = "n/a"
		infoColor = Unavailable
	}
	drawTextRight(img, body, 468, 274, infoColor, ip)

	rxColor, txColor := NetRX, NetTX
	if !netw.LinkUp {
		rxColor, txColor = Unavailable, Unavailable
	}

	drawText(img, small, 12, 302, rxColor, "↓ RX "+formatRate(netw.RX))
	drawText(img, small, 250, 302, txColor, "↑ TX "+formatRate(netw.TX))
}

func formatRate(g model.Gauge[model.BytesPerSecond]) string {
	if !g.HasValue() {
		return "n/a"
	}

	bits := float64(g.Value) * 8
	switch {
	case bits >= 1_000_000_000:
		return fmt.Sprintf("%.1f Gbps", bits/1_000_000_000)
	case bits >= 1_000_000:
		return fmt.Sprintf("%.1f Mbps", bits/1_000_000)
	case bits >= 1_000:
		return fmt.Sprintf("%.1f Kbps", bits/1_000)
	default:
		return fmt.Sprintf("%.0f bps", bits)
	}
}
