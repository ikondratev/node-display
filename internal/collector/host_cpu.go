package collector

import (
	"time"

	"github.com/ikondratev/node-display/internal/model"
)

func (h *Host) collectCPU(now time.Time) model.CPU {
	var cpu model.CPU

	if data, err := h.readFile("cpuinfo"); err == nil {
		cpu.Model, cpu.PhysicalCores, cpu.LogicalCPUs = ParseCPUInfo(data)
	}

	cpu.Load1, cpu.Load5, cpu.Load15 = h.collectLoad(now)
	cpu.Usage, cpu.PerCPU = h.collectUsage(now)
	return cpu
}

func (h *Host) collectLoad(now time.Time) (l1, l5, l15 model.Gauge[float64]) {
	unavailable := model.Gauge[float64]{Availability: model.AvailabilityUnavailable, CollectedAt: now}

	data, err := h.readFile("loadavg")
	if err != nil {
		return unavailable, unavailable, unavailable
	}
	v1, v5, v15, err := ParseLoadAvg(data)
	if err != nil {
		return unavailable, unavailable, unavailable
	}

	ok := func(v float64) model.Gauge[float64] {
		return model.Gauge[float64]{Value: v, Availability: model.AvailabilityOK, CollectedAt: now}
	}
	return ok(v1), ok(v5), ok(v15)
}

func (h *Host) collectUsage(now time.Time) (model.Gauge[model.Percent], []model.Gauge[model.Percent]) {
	data, err := h.readFile("stat")
	if err != nil {
		h.hasPrev = false
		return model.Gauge[model.Percent]{Availability: model.AvailabilityUnavailable, CollectedAt: now}, nil
	}
	curr, err := ParseStat(data)
	if err != nil {
		h.hasPrev = false
		return model.Gauge[model.Percent]{Availability: model.AvailabilityUnavailable, CollectedAt: now}, nil
	}

	prev, hasPrev := h.prev, h.hasPrev
	h.prev, h.hasPrev = curr, true

	total := usageGauge(prev.Total, curr.Total, hasPrev, now)

	perCPU := make([]model.Gauge[model.Percent], len(curr.PerCPU))
	samePerCPU := hasPrev && len(prev.PerCPU) == len(curr.PerCPU)
	for i := range curr.PerCPU {
		var p CPUTicks
		if samePerCPU {
			p = prev.PerCPU[i]
		}
		perCPU[i] = usageGauge(p, curr.PerCPU[i], samePerCPU, now)
	}
	return total, perCPU
}

func usageGauge(prev, curr CPUTicks, hasPrev bool, now time.Time) model.Gauge[model.Percent] {
	if !hasPrev {
		return model.Gauge[model.Percent]{Availability: model.AvailabilityUnknown, CollectedAt: now}
	}
	v, ok := CPUUsage(prev, curr)
	if !ok {
		return model.Gauge[model.Percent]{Availability: model.AvailabilityUnknown, CollectedAt: now}
	}
	return model.Gauge[model.Percent]{Value: v, Availability: model.AvailabilityOK, CollectedAt: now}
}
