package model

import "time"

type Gauge[T any] struct {
	Value        T
	Availability Availability
	CollectedAt  time.Time
}

func (g Gauge[T]) OK() bool {
	return g.Availability == AvailabilityOK
}

func (g Gauge[T]) HasValue() bool {
	return g.Availability == AvailabilityOK || g.Availability == AvailabilityStale
}
