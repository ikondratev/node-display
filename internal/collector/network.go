package collector

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/ikondratev/node-display/internal/model"
)

type NetCounters struct {
	RXBytes uint64
	TXBytes uint64
}

type NetSample struct {
	Interface string
	RXBytes   uint64
	TXBytes   uint64
	At        time.Time
}

func ParseNetDev(data string) (map[string]NetCounters, error) {
	out := make(map[string]NetCounters)

	for _, line := range strings.Split(data, "\n") {
		name, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		iface := strings.TrimSpace(name)
		fields := strings.Fields(rest)
		if iface == "" || len(fields) < 9 {
			continue
		}

		rx, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse %s rx bytes: %w", iface, err)
		}

		tx, err := strconv.ParseUint(fields[8], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse %s tx bytes: %w", iface, err)
		}

		out[iface] = NetCounters{RXBytes: rx, TXBytes: tx}
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no network interfaces in net/dev")
	}

	return out, nil
}

func ParseDefaultRoute(data string) (string, bool) {
	bestIface := ""
	bestMetric := int(^uint(0) >> 1)
	found := false

	for i, line := range strings.Split(data, "\n") {
		if i == 0 {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}
		if fields[1] != "00000000" {
			continue
		}

		metric, err := strconv.Atoi(fields[6])
		if err != nil {
			continue
		}
		if !found || metric < bestMetric {
			bestIface = fields[0]
			bestMetric = metric
			found = true
		}
	}

	return bestIface, found
}

func ByteRate(prev, curr uint64, elapsed time.Duration) (model.BytesPerSecond, bool) {
	if elapsed <= 0 || curr < prev {
		return 0, false
	}

	delta := float64(curr - prev)
	return model.BytesPerSecond(delta / elapsed.Seconds()), true
}

func (h *Host) collectNetwork(now time.Time) model.Network {
	unavail := model.Gauge[model.BytesPerSecond]{
		Availability: model.AvailabilityUnavailable,
		CollectedAt:  now,
	}

	counters, err := h.readNetDev()
	if err != nil {
		h.hasPrevNet = false
		iface, ipv4, up := fallbackInterface()
		return model.Network{
			Interface: iface,
			LinkUp:    up,
			IPv4:      ipv4,
			RX:        unavail,
			TX:        unavail,
		}
	}

	iface := h.pickInterface(counters)
	if iface == "" {
		h.hasPrevNet = false
		return model.Network{RX: unavail, TX: unavail}
	}

	sample, ok := counters[iface]
	if !ok {
		h.hasPrevNet = false
		return model.Network{Interface: iface, RX: unavail, TX: unavail}
	}

	ipv4, up := interfaceAddr(iface)
	netw := model.Network{
		Interface: iface,
		LinkUp:    up,
		IPv4:      ipv4,
	}

	curr := NetSample{
		Interface: iface,
		RXBytes:   sample.RXBytes,
		TXBytes:   sample.TXBytes,
		At:        now,
	}

	prev, hasPrev := h.prevNet, h.hasPrevNet
	h.prevNet, h.hasPrevNet = curr, true

	if !hasPrev || prev.Interface != iface {
		unknown := model.Gauge[model.BytesPerSecond]{
			Availability: model.AvailabilityUnknown,
			CollectedAt:  now,
		}
		netw.RX = unknown
		netw.TX = unknown
		return netw
	}

	elapsed := now.Sub(prev.At)
	rx, rxOK := ByteRate(prev.RXBytes, curr.RXBytes, elapsed)
	tx, txOK := ByteRate(prev.TXBytes, curr.TXBytes, elapsed)
	if !rxOK || !txOK {
		unknown := model.Gauge[model.BytesPerSecond]{
			Availability: model.AvailabilityUnknown,
			CollectedAt:  now,
		}
		netw.RX = unknown
		netw.TX = unknown
		return netw
	}

	netw.RX = model.Gauge[model.BytesPerSecond]{Value: rx, Availability: model.AvailabilityOK, CollectedAt: now}
	netw.TX = model.Gauge[model.BytesPerSecond]{Value: tx, Availability: model.AvailabilityOK, CollectedAt: now}
	return netw
}

func (h *Host) readNetDev() (map[string]NetCounters, error) {
	data, err := h.readFile("net/dev")
	if err != nil {
		return nil, err
	}
	return ParseNetDev(data)
}

func (h *Host) pickInterface(counters map[string]NetCounters) string {
	if data, err := h.readFile("net/route"); err == nil {
		if iface, ok := ParseDefaultRoute(data); ok {
			return iface
		}
	}

	iface, _, _ := fallbackInterface()
	if _, ok := counters[iface]; ok {
		return iface
	}

	for name := range counters {
		if name != "lo" {
			return name
		}
	}

	return ""
}

func fallbackInterface() (iface, ipv4 string, up bool) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", "", false
	}

	for _, candidate := range ifaces {
		if candidate.Flags&net.FlagLoopback != 0 {
			continue
		}
		if candidate.Flags&net.FlagUp == 0 {
			continue
		}

		addr, _ := ipv4Of(candidate)
		if addr == "" {
			continue
		}

		return candidate.Name, addr, true
	}

	return "", "", false
}

func interfaceAddr(name string) (ipv4 string, up bool) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return "", false
	}

	addr, _ := ipv4Of(*iface)
	return addr, iface.Flags&net.FlagUp != 0
}

func ipv4Of(iface net.Interface) (string, error) {
	addrs, err := iface.Addrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipNet.IP.To4()
		if ip == nil {
			continue
		}
		return ip.String(), nil
	}

	return "", nil
}
