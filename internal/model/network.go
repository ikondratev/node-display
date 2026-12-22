package model

type Network struct {
	Interface string
	LinkUp    bool
	IPv4      string
	RX        Gauge[BytesPerSecond]
	TX        Gauge[BytesPerSecond]
}
