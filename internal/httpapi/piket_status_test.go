package httpapi

import (
	"testing"
	"time"
)

func TestPiketClassStatusFollowsTheClock(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	now := time.Date(2026, 12, 5, 9, 0, 0, 0, wib)

	cases := []struct {
		start, end string
		want       string
	}{
		{"10:00", "11:30", "TERJADWAL"},
		{"08:00", "10:00", "BERLANGSUNG"},
		{"07:00", "08:30", "SELESAI"},
		{"", "10:00", "JAM TIDAK LENGKAP"},
	}
	for _, tc := range cases {
		status, class, note := piketClassStatus(tc.start, tc.end, now)
		if status != tc.want {
			t.Fatalf("slot %s-%s = %q, want %q", tc.start, tc.end, status, tc.want)
		}
		if class == "" || note == "" {
			t.Fatalf("slot %s-%s has empty class/note", tc.start, tc.end)
		}
	}
}
