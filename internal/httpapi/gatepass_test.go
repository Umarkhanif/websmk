package httpapi

import "testing"

// The gate pass code is short and printed on the piket screen, so it must be
// stable for one day and change with the day, the log type, and the secret.
func TestGatePassCodeBindsDateTypeAndSecret(t *testing.T) {
	base := gatePassCode("rahasia", "1234567890", "IZIN_KELUAR_SEMENTARA", "2026-12-10")
	if len(base) != 8 {
		t.Fatalf("pass code length = %d, want 8", len(base))
	}
	if again := gatePassCode("rahasia", "1234567890", "IZIN_KELUAR_SEMENTARA", "2026-12-10"); again != base {
		t.Fatalf("pass code is not stable: %q vs %q", again, base)
	}
	if other := gatePassCode("rahasia", "1234567890", "IZIN_KELUAR_SEMENTARA", "2026-12-11"); other == base {
		t.Fatal("pass code must change with the school date")
	}
	if other := gatePassCode("rahasia", "1234567890", "TERLAMBAT_MASUK", "2026-12-10"); other == base {
		t.Fatal("pass code must change with the log type")
	}
	if other := gatePassCode("rahasia-lain", "1234567890", "IZIN_KELUAR_SEMENTARA", "2026-12-10"); other == base {
		t.Fatal("pass code must depend on the secret")
	}
}
