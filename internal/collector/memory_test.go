package collector

import "testing"

func TestParseMemInfo(t *testing.T) {
	data := "MemTotal:       16384000 kB\nMemFree:         2000000 kB\nMemAvailable:   12288000 kB\n"
	total, avail, err := ParseMemInfo(data)

	if err != nil {
		t.Fatalf("ParseMemInfo: %v", err)
	}

	if total != 16384000*1024 {
		t.Errorf("total = %d, want %d", total, 16384000*1024)
	}

	if avail != 12288000*1024 {
		t.Errorf("available = %d, want %d", avail, 12288000*1024)
	}
}
