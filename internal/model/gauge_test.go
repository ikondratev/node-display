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
}
