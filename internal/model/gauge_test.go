package model

import (
	"testing"
	"time"
)

func TestGaugeAvailability(t *testing.T) {
	tests := []struct {
		name         string
		gauge        Gauge[Percent]
		wantOk       bool
		wantHasValue bool
	}{
		{
			name:         "valid zero",
			gauge:        Gauge[Percent]{Value: 0, Availability: AvailabilityOK},
			wantOk:       true,
			wantHasValue: true,
		},
		{
			name:         "valid temperature",
			gauge:        Gauge[Percent]{Value: 47, Availability: AvailabilityOK},
			wantOk:       true,
			wantHasValue: true,
		},
		{
			name:         "unknown zero value",
			gauge:        Gauge[Percent]{},
			wantOk:       false,
			wantHasValue: false,
		},
		{
			name:         "unavailable",
			gauge:        Gauge[Percent]{Value: 0, Availability: AvailabilityUnavailable},
			wantOk:       false,
			wantHasValue: false,
		},
		{
			name:         "stale",
			gauge:        Gauge[Percent]{Value: 47, Availability: AvailabilityStale},
			wantOk:       false,
			wantHasValue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.gauge.OK(); got != tt.wantOk {
				t.Errorf("OK()= %v, want %v", got, tt.wantOk)
			}
			if got := tt.gauge.HasValue(); got != tt.wantHasValue {
				t.Errorf("HasValue()= %v, want %v", got, tt.wantHasValue)
			}
		})
	}
}

func TestFixtureSnapshot(t *testing.T) {
	collectedAt := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	got := FixtureSnapshot(collectedAt)

	if got.Hostname != "seneca" {
		t.Errorf("Hostname = %q, want %q", got.Hostname, "seneca")
	}

	if !got.CPUTemperature.OK() {
		t.Errorf("CPUTemperature.OK() = false, want true")
	}

	if got.CPUTemperature.Value != 47 {
		t.Errorf("CPUTemperature.Value = %v, want 47", got.CPUTemperature.Value)
	}

	if got.CPU.Model != "Intel(R) Core(TM) i5-5300U" {
		t.Errorf("CPU.Model = %q, want i5-5300U model", got.CPU.Model)
	}

	if got.CPU.PhysicalCores != 2 {
		t.Errorf("CPU.PhysicalCores = %d, want 2", got.CPU.PhysicalCores)
	}

	if got.CPU.LogicalCPUs != 4 {
		t.Errorf("CPU.LogicalCPUs = %d, want 4", got.CPU.LogicalCPUs)
	}

	if !got.CPU.Usage.OK() || got.CPU.Usage.Value != 23 {
		t.Errorf("CPU.Usage = %+v, want 23%% OK", got.CPU.Usage)
	}

	if len(got.CPU.PerCPU) != 4 {
		t.Errorf("len(CPU.PerCPU) = %d, want 4", len(got.CPU.PerCPU))
	}

	if !got.CPU.Load1.OK() || got.CPU.Load1.Value != 0.42 {
		t.Errorf("CPU.Load1 = %+v, want 0.42 OK", got.CPU.Load1)
	}
}
