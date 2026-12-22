package collector

import (
	"testing"
	"time"
)

func TestParseNetDev(t *testing.T) {
	data := "" +
		"Inter-|   Receive                                                |  Transmit\n" +
		" face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed\n" +
		"    lo: 1000 1 0 0 0 0 0 0 2000 1 0 0 0 0 0 0\n" +
		"wlp2s0: 5000 2 0 0 0 0 0 0 7000 3 0 0 0 0 0 0\n"

	got, err := ParseNetDev(data)
	if err != nil {
		t.Fatalf("ParseNetDev: %v", err)
	}

	if got["wlp2s0"].RXBytes != 5000 {
		t.Errorf("ParseNetDev() wlp2s0 RXBytes = %d, want %d", got["wlp2s0"].RXBytes, 5000)
	}
	if got["wlp2s0"].TXBytes != 7000 {
		t.Errorf("ParseNetDev() wlp2s0 TXBytes = %d, want %d", got["wlp2s0"].TXBytes, 7000)
	}
}

func TestParseDefaultRoute(t *testing.T) {
	data := "" +
		"Iface\tDestination\tGateway\tFlags\tRefCnt\tUse\tMetric\tMask\tMTU\tWindow\tIRTT\n" +
		"wlp2s0\t00000000\t010010AC\t0003\t0\t0\t600\t00000000\t0\t0\t0\n" +
		"eth0\t00000000\t010010AC\t0003\t0\t0\t100\t00000000\t0\t0\t0\n" +
		"wlp2s0\t0000FEA9\t00000000\t0001\t0\t0\t1000\t0000FFFF\t0\t0\t0\n"

	got, ok := ParseDefaultRoute(data)
	if !ok {
		t.Fatal("ParseDefaultRoute() ok = false, want true")
	}
	if got != "eth0" {
		t.Errorf("ParseDefaultRoute() = %q, want %q", got, "eth0")
	}
}

func TestByteRate(t *testing.T) {
	tests := []struct {
		name    string
		prev    uint64
		curr    uint64
		elapsed time.Duration
		want    float64
		wantOK  bool
	}{
		{
			name:    "one second 125000 bytes",
			prev:    1000,
			curr:    126000,
			elapsed: time.Second,
			want:    125000,
			wantOK:  true,
		},
		{
			name:    "zero elapsed",
			prev:    1000,
			curr:    2000,
			elapsed: 0,
			wantOK:  false,
		},
		{
			name:    "counter reset",
			prev:    5000,
			curr:    100,
			elapsed: time.Second,
			wantOK:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ByteRate(tt.prev, tt.curr, tt.elapsed)
			if ok != tt.wantOK {
				t.Fatalf("ByteRate() ok = %v, want %v", ok, tt.wantOK)
			}
			if !tt.wantOK {
				return
			}
			if float64(got) != tt.want {
				t.Errorf("ByteRate() = %v, want %v", got, tt.want)
			}
		})
	}
}
