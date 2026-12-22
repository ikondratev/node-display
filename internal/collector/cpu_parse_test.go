package collector

import "testing"

func TestCPUUsage(t *testing.T) {
	tests := []struct {
		name   string
		prev   CPUTicks
		curr   CPUTicks
		want   float64
		wantOK bool
	}{
		{
			name:   "idle 0 percent",
			prev:   CPUTicks{Total: 100, Idle: 100},
			curr:   CPUTicks{Total: 200, Idle: 200},
			want:   0,
			wantOK: true,
		},
		{
			name:   "50 percent busy",
			prev:   CPUTicks{Total: 100, Idle: 50},
			curr:   CPUTicks{Total: 200, Idle: 100},
			want:   50,
			wantOK: true,
		},
		{
			name:   "no progress",
			prev:   CPUTicks{Total: 100, Idle: 50},
			curr:   CPUTicks{Total: 100, Idle: 50},
			wantOK: false,
		},
		{
			name:   "counter reset",
			prev:   CPUTicks{Total: 200, Idle: 100},
			curr:   CPUTicks{Total: 50, Idle: 20},
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := CPUUsage(tt.prev, tt.curr)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if ok && float64(got) != tt.want {
				t.Errorf("usage = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseLoadAvg(t *testing.T) {
	l1, l5, l15, err := ParseLoadAvg("0.42 0.38 0.31 1/123 4567\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if l1 != 0.42 || l5 != 0.38 || l15 != 0.31 {
		t.Errorf("got (%v, %v, %v), want (0.42, 0.38, 0.31)", l1, l5, l15)
	}
}

func TestParseStat(t *testing.T) {
	data := "cpu  10 0 5 80 5 0 0 0 7 0\ncpu0 5 0 2 40 3 0 0 0 0 0\ncpu1 5 0 3 40 2 0 0 0 0 0\nintr 123\n"
	got, err := ParseStat(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Total.Total != 100 || got.Total.Idle != 85 {
		t.Errorf("Total = %+v, want {Total:100 Idle:85}", got.Total)
	}

	if len(got.PerCPU) != 2 {
		t.Errorf("len(PerCPU) = %d, want 2", len(got.PerCPU))
	}
}

func TestParseCPUInfo(t *testing.T) {
	data := "processor\t: 0\nmodel name\t: Intel(R) Core(TM) i5-5300U\ncpu cores\t: 2\n\nprocessor\t: 1\nmodel name\t: Intel(R) Core(TM) i5-5300U\ncpu cores\t: 2\n"
	name, cores, logical := ParseCPUInfo(data)
	if name != "Intel(R) Core(TM) i5-5300U" || cores != 2 || logical != 2 {
		t.Errorf("got (%q, %d, %d)", name, cores, logical)
	}
}
