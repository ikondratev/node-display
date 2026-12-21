package collector

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ikondratev/node-display/internal/model"
)

type CPUTicks struct {
	Total uint64
	Idle  uint64
}

type StatSample struct {
	Total  CPUTicks
	PerCPU []CPUTicks
}

func ParseStat(data string) (StatSample, error) {
	var sample StatSample
	foundTotal := false

	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		name := fields[0]
		if name != "cpu" && !strings.HasPrefix(name, "cpu") {
			continue
		}

		ticks, err := parseCPUFields(fields[1:])
		if err != nil {
			return StatSample{}, fmt.Errorf("parse %s: %w", name, err)
		}

		if name == "cpu" {
			sample.Total = ticks
			foundTotal = true
			continue
		}
		sample.PerCPU = append(sample.PerCPU, ticks)
	}

	if !foundTotal {
		return StatSample{}, fmt.Errorf("missing aggregate cpu line")
	}

	return sample, nil
}

func parseCPUFields(fields []string) (CPUTicks, error) {
	var total, idle uint64
	for i, raw := range fields {
		if i >= 8 {
			break
		}

		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return CPUTicks{}, err
		}
		total += v
		// field 3 = idle, field 4 = iowait
		if i == 3 || i == 4 {
			idle += v
		}
	}

	return CPUTicks{Total: total, Idle: idle}, nil
}

func CPUUsage(prev, curr CPUTicks) (model.Percent, bool) {
	if curr.Total <= prev.Total || curr.Idle < prev.Idle {
		return 0, false
	}

	totalDelta := curr.Total - prev.Total
	idleDelta := curr.Idle - prev.Idle
	if idleDelta > totalDelta {
		return 0, false
	}
	busy := float64(totalDelta-idleDelta) / float64(totalDelta) * 100

	return model.Percent(busy), true
}

func ParseLoadAvg(data string) (l1, l5, l15 float64, err error) {
	fields := strings.Fields(data)
	if len(fields) < 3 {
		return 0, 0, 0, fmt.Errorf("invalid loadavg: %q", strings.TrimSpace(data))
	}

	l1, err = strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, 0, 0, err
	}

	l5, err = strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return 0, 0, 0, err
	}

	l15, err = strconv.ParseFloat(fields[2], 64)
	if err != nil {
		return 0, 0, 0, err
	}

	return l1, l5, l15, nil
}

func ParseCPUInfo(data string) (modelName string, physicalCores, logicalCPUs int) {
	for _, line := range strings.Split(data, "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)

		switch key {
		case "processor":
			logicalCPUs++
		case "model name":
			if modelName == "" {
				modelName = val
			}
		case "cpu cores":
			if physicalCores == 0 {
				if n, err := strconv.Atoi(val); err == nil {
					physicalCores = n
				}
			}
		}
	}

	return modelName, physicalCores, logicalCPUs
}
