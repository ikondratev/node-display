package collector

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFixtureFile(t *testing.T, root, rel, contents string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseMillidegrees(t *testing.T) {
	got, err := ParseMillidegrees("27800\n")
	if err != nil {
		t.Fatalf("ParseMillidegrees: %v", err)
	}
	if got != 27.8 {
		t.Errorf("ParseMillidegrees = %v, want 27.8", got)
	}
}

func TestCollectTemperatures(t *testing.T) {
	root := t.TempDir()

	writeFixtureFile(t, root, "class/hwmon/hwmon0/name", "acpitz\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon0/temp1_input", "27800\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon0/temp2_input", "29800\n")

	writeFixtureFile(t, root, "class/hwmon/hwmon1/name", "iwlwifi_1\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon1/temp1_input", "42000\n")

	writeFixtureFile(t, root, "class/hwmon/hwmon2/name", "coretemp\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon2/temp1_label", "Package id 0\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon2/temp1_input", "34000\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon2/temp2_label", "Core 0\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon2/temp2_input", "33000\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon2/temp3_label", "Core 1\n")
	writeFixtureFile(t, root, "class/hwmon/hwmon2/temp3_input", "34000\n")

	h := &Host{sysRoot: root}
	got := h.collectTemperatures(time.Now().UTC())

	want := []struct {
		label string
		value float64
	}{
		{"PKG", 34},
		{"CORE0", 33},
		{"CORE1", 34},
		{"WiFi", 42},
		{"ACPI0", 27.8},
		{"ACPI1", 29.8},
	}

	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}

	for i, tt := range want {
		if got[i].Label != tt.label {
			t.Errorf("got[%d].Label = %q, want %q", i, got[i].Label, tt.label)
		}
		if float64(got[i].Value.Value) != tt.value {
			t.Errorf("got[%d].Value = %v, want %v", i, got[i].Value.Value, tt.value)
		}
	}
}
