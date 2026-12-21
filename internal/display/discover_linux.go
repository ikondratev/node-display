//go:build linux

package display

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func FindDisplayPort() (string, error) {
	entries, err := os.ReadDir("/dev/serial/by-id")
	if err != nil {
		return "", err
	}

	var matches []string
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "USB35INCHIPSV2") {
			matches = append(matches, filepath.Join("/dev/serial/by-id", entry.Name()))
		}
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("turing display not found")
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("multiple turing displays found: %v", matches)
	}
}
