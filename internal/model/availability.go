package model

import "fmt"

const (
	AvailabilityUnknown Availability = iota
	AvailabilityOK
	AvailabilityUnavailable
	AvailabilityStale
)

type Availability uint8

func (a Availability) String() string {
	switch a {
	case AvailabilityUnknown:
		return "unknown"
	case AvailabilityOK:
		return "ok"
	case AvailabilityUnavailable:
		return "unavailable"
	case AvailabilityStale:
		return "stale"
	default:
		return fmt.Sprintf("Availability(%d)", a)
	}
}
