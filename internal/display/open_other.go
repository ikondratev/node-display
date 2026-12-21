//go:build !linux

package display

import (
	"fmt"
	"go.bug.st/serial"
)

func OpenPort(path string) (serial.Port, error) {
	return nil, fmt.Errorf("display serial not supported")
}
