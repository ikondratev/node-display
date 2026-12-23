package model

import "time"

type Snapshot struct {
	Hostname       string
	CollectedAt    time.Time
	CPU            CPU
	CPUTemperature Gauge[Celsius]
	Temperatures   []Temperature
	Memory         Memory
	Network        Network
}

type Temperature struct {
	Label string
	Value Gauge[Celsius]
}

func FixtureSnapshot(collectedAt time.Time) Snapshot {
	ok := func(v Percent) Gauge[Percent] {
		return Gauge[Percent]{
			Value:        v,
			Availability: AvailabilityOK,
			CollectedAt:  collectedAt,
		}
	}

	load := func(v float64) Gauge[float64] {
		return Gauge[float64]{
			Value:        v,
			Availability: AvailabilityOK,
			CollectedAt:  collectedAt,
		}
	}

	return Snapshot{
		Hostname:    "seneca",
		CollectedAt: collectedAt,
		CPU: CPU{
			Model:         "Intel(R) Core(TM) i5-5300U",
			PhysicalCores: 2,
			LogicalCPUs:   4,
			Usage:         ok(23),
			PerCPU:        []Gauge[Percent]{ok(10), ok(40), ok(18), ok(25)},
			Load1:         load(0.42),
			Load5:         load(0.38),
			Load15:        load(0.31),
		},
		CPUTemperature: Gauge[Celsius]{
			Value:        47,
			Availability: AvailabilityOK,
			CollectedAt:  collectedAt,
		},
	}
}
