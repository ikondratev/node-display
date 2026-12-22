package model

type Memory struct {
	Total     Gauge[Bytes]
	Available Gauge[Bytes]
	Used      Gauge[Bytes]
	Usage     Gauge[Percent]
}
