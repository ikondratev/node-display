package collector

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ikondratev/node-display/internal/model"
)

func ParseMillidegrees(data string) (model.Celsius, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(data), 10, 64)
	if err != nil {
		return 0, err
	}

	if v < -50000 || v > 150000 {
		return 0, fmt.Errorf("temperature out of range: %d millidegrees", v)
	}

	return model.Celsius(float64(v) / 1000), nil
}

func (h *Host) collectTemperatures(now time.Time) []model.Temperature {
	base := filepath.Join(h.sysRoot, "class", "hwmon")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}

	var out []model.Temperature
	acpi := 0

	for _, entry := range entries {
		hwmonPath := filepath.Join(base, entry.Name())
		nameData, err := os.ReadFile(filepath.Join(hwmonPath, "name"))
		if err != nil {
			continue
		}
		chip := strings.TrimSpace(string(nameData))
		files, err := os.ReadDir(hwmonPath)
		if err != nil {
			continue
		}
		var indexes []int
		for _, file := range files {
			name := file.Name()
			if !strings.HasPrefix(name, "temp") || !strings.HasSuffix(name, "_input") {
				continue
			}
			indexText := strings.TrimSuffix(strings.TrimPrefix(name, "temp"), "_input")
			index, err := strconv.Atoi(indexText)
			if err != nil {
				continue
			}
			indexes = append(indexes, index)
		}

		sort.Ints(indexes)
		for _, index := range indexes {
			inputData, err := os.ReadFile(filepath.Join(hwmonPath, fmt.Sprintf("temp%d_input", index)))
			if err != nil {
				continue
			}

			value, err := ParseMillidegrees(string(inputData))
			if err != nil {
				continue
			}

			label := readTempLabel(hwmonPath, index)
			display := displayTempLabel(chip, label, index, acpi)
			if chip == "acpitz" {
				acpi++
			}

			if display == "" {
				continue
			}

			out = append(out, model.Temperature{
				Label: display,
				Value: model.Gauge[model.Celsius]{
					Value:        value,
					Availability: model.AvailabilityOK,
					CollectedAt:  now,
				},
			})
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return tempOrder(out[i].Label) < tempOrder(out[j].Label)
	})

	return out
}

func readTempLabel(hwmonPath string, index int) string {
	data, err := os.ReadFile(filepath.Join(hwmonPath, fmt.Sprintf("temp%d_label", index)))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(data))
}

func displayTempLabel(chip, label string, index, acpi int) string {
	switch {
	case chip == "coretemp" && strings.HasPrefix(label, "Package"):
		return "PKG"
	case chip == "coretemp" && strings.HasPrefix(label, "Core "):
		return "CORE" + strings.TrimPrefix(label, "Core ")
	case strings.HasPrefix(chip, "iwlwifi"):
		return "WiFi"
	case chip == "acpitz":
		return fmt.Sprintf("ACPI%d", acpi)
	default:
		return ""
	}
}

func tempOrder(label string) int {
	switch {
	case label == "PKG":
		return 0
	case strings.HasPrefix(label, "CORE"):
		n, _ := strconv.Atoi(strings.TrimPrefix(label, "CORE"))
		return 10 + n
	case label == "WiFi":
		return 40
	case strings.HasPrefix(label, "ACPI"):
		n, _ := strconv.Atoi(strings.TrimPrefix(label, "ACPI"))
		return 50 + n
	default:
		return 100
	}
}

func packageTemperature(temps []model.Temperature, now time.Time) model.Gauge[model.Celsius] {
	for _, temp := range temps {
		if temp.Label == "PKG" {
			return temp.Value
		}
	}

	return model.Gauge[model.Celsius]{
		Availability: model.AvailabilityUnavailable,
		CollectedAt:  now,
	}
}
