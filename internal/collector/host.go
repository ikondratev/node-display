package collector

import (
	"os"
	"path/filepath"
	"time"

	"github.com/ikondratev/node-display/internal/model"
)

type Host struct {
	procRoot string
	prev     StatSample
	hasPrev  bool
}

func NewHost(procRoot string) *Host {
	return &Host{procRoot: procRoot}
}

func (h *Host) Collect(now time.Time) model.Snapshot {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	return model.Snapshot{
		Hostname:    hostname,
		CollectedAt: now,
		CPU:         h.collectCPU(now),
		CPUTemperature: model.Gauge[model.Celsius]{
			Availability: model.AvailabilityUnavailable,
			CollectedAt:  now,
		},
	}
}

func (h *Host) readFile(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(h.procRoot, name))
	return string(data), err
}
