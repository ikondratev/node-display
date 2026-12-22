package collector

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ikondratev/node-display/internal/model"
)

func ParseMemInfo(data string) (total, available model.Bytes, err error) {
	var hasTotal, hasAvailable bool

	for _, line := range strings.Split(data, "\n") {
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}

		switch key {
		case "MemTotal":
			v, parseErr := strconv.ParseUint(fields[0], 10, 64)
			if parseErr != nil {
				return 0, 0, fmt.Errorf("parse MemTotal: %w", parseErr)
			}

			total = model.Bytes(v * 1024)
			hasTotal = true
		case "MemAvailable":
			v, parseErr := strconv.ParseUint(fields[0], 10, 64)
			if parseErr != nil {
				return 0, 0, fmt.Errorf("parse MemAvailable: %w", parseErr)
			}

			available = model.Bytes(v * 1024)
			hasAvailable = true
		}
	}

	if !hasTotal || !hasAvailable || total == 0 {
		return 0, 0, fmt.Errorf("missing MemTotal or MemAvailable")
	}

	return total, available, nil
}

func (h *Host) collectMemory(now time.Time) model.Memory {
	unavailBytes := model.Gauge[model.Bytes]{Availability: model.AvailabilityUnavailable, CollectedAt: now}
	unavailPct := model.Gauge[model.Percent]{Availability: model.AvailabilityUnavailable, CollectedAt: now}

	data, err := h.readFile("meminfo")
	if err != nil {
		return model.Memory{
			Total:     unavailBytes,
			Available: unavailBytes,
			Used:      unavailBytes,
			Usage:     unavailPct,
		}
	}

	total, available, err := ParseMemInfo(data)
	if err != nil {
		return model.Memory{
			Total:     unavailBytes,
			Available: unavailBytes,
			Used:      unavailBytes,
			Usage:     unavailPct,
		}
	}

	var used model.Bytes
	if total > available {
		used = total - available
	}

	usage := model.Percent(float64(used) / float64(total) * 100)

	okBytes := func(v model.Bytes) model.Gauge[model.Bytes] {
		return model.Gauge[model.Bytes]{Value: v, Availability: model.AvailabilityOK, CollectedAt: now}
	}

	return model.Memory{
		Total:     okBytes(total),
		Available: okBytes(available),
		Used:      okBytes(used),
		Usage:     model.Gauge[model.Percent]{Value: usage, Availability: model.AvailabilityOK, CollectedAt: now},
	}
}
