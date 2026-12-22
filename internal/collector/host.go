package collector

import (
	"os"
	"path/filepath"
	"time"

	"github.com/ikondratev/node-display/internal/model"
)

type Host struct {
	procRoot   string
	sysRoot    string
	prev       StatSample
	hasPrev    bool
	prevNet    NetSample
	hasPrevNet bool
}

func NewHost(procRoot string) *Host {
	return &Host{procRoot: procRoot, sysRoot: "/sys"}
}

func (h *Host) Collect(now time.Time) model.Snapshot {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	temps := h.collectTemperatures(now)

	return model.Snapshot{
		Hostname:       hostname,
		CollectedAt:    now,
		CPU:            h.collectCPU(now),
		CPUTemperature: packageTemperature(temps, now),
		Temperatures:   temps,
		Memory:         h.collectMemory(now),
		Network:        h.collectNetwork(now),
	}
}

func (h *Host) readFile(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(h.procRoot, name))
	return string(data), err
}
