package model

import "time"

type Snapshot struct {
	Hostname       string
	CollectedAt    time.Time
	CPUTemperature Gauge[Celsius]
}

func FixtureSnapshot(collectedAt time.Time) Snapshot {
	return Snapshot{
		Hostname:    "seneca",
		CollectedAt: collectedAt,
		CPUTemperature: Gauge[Celsius]{
			Value:        47,
			Availability: AvailabilityOK,
			CollectedAt:  collectedAt,
		},
	}
}
