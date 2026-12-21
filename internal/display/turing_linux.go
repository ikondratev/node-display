//go:build linux

package display

import (
	"fmt"
	"image"

	"go.bug.st/serial"
)

const (
	cmdSetOrientation    = 121
	cmdDisplayBitmap     = 197
	orientationLandscape = 2
	frameWidth           = 480
	frameHeight          = 320
)

func ShowFrame(port serial.Port, img image.Image) error {
	bounds := img.Bounds()
	if bounds.Dx() != frameWidth || bounds.Dy() != frameHeight {
		return fmt.Errorf("frame size %dx%d, want %dx%d", bounds.Dx(), bounds.Dy(), frameWidth, frameHeight)
	}

	if err := setLandscape(port); err != nil {
		return err
	}

	cmd := encodeCommand(cmdDisplayBitmap, 0, 0, frameWidth-1, frameHeight-1)
	if err := fill(port, cmd); err != nil {
		return err
	}

	pixels := make([]byte, 0, frameWidth*frameHeight*2)
	for y := 0; y < frameHeight; y++ {
		for x := 0; x < frameWidth; x++ {
			r, g, b, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			lo, hi := rgb565LE(uint8(r>>8), uint8(g>>8), uint8(b>>8))
			pixels = append(pixels, lo, hi)
		}
	}

	chunkSize := frameWidth * 8
	for start := 0; start < len(pixels); start += chunkSize {
		end := start + chunkSize
		if end > len(pixels) {
			end = len(pixels)
		}
		if err := fill(port, pixels[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func fill(port serial.Port, data []byte) error {
	for len(data) > 0 {
		n, err := port.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("serial write return 0 bytes")
		}
		data = data[n:]
	}

	return nil
}

func encodeCommand(cmd byte, x, y, ex, ey int) []byte {
	return []byte{
		byte(x >> 2),
		byte(((x & 3) << 6) + (y >> 4)),
		byte(((y & 15) << 4) + (ex >> 6)),
		byte(((ex & 63) << 2) + (ey >> 8)),
		byte(ey & 255),
		cmd,
	}
}

func rgb565LE(r, g, b uint8) (byte, byte) {
	v := uint16(r>>3)<<11 | uint16(g>>2)<<5 | uint16(b>>3)
	return byte(v), byte(v >> 8)
}

func setLandscape(port serial.Port) error {
	buf := make([]byte, 16)

	copy(buf, encodeCommand(cmdSetOrientation, 0, 0, 0, 0))

	buf[6] = orientationLandscape + 100
	buf[7] = byte(frameWidth >> 8)
	buf[8] = byte(frameWidth & 255)
	buf[9] = byte(frameHeight >> 8)
	buf[10] = byte(frameHeight & 255)

	return fill(port, buf)
}
