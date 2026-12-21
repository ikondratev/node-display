package model

type CPU struct {
	Model         string
	PhysicalCores int
	LogicalCPUs   int
	Usage         Gauge[Percent]
	PerCPU        []Gauge[Percent]
	Load1         Gauge[float64]
	Load5         Gauge[float64]
	Load15        Gauge[float64]
}
