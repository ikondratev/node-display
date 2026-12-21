//go:build !linux

package display

import "fmt"

func FindDisplayPort() (string, error) {
	return "", fmt.Errorf("display discovery not supported")
}
