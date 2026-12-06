package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

func TestPeerReportIdentityRoundTrip(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	p := NewPostgres(pool)

	reportID := fmt.Sprintf("itest-pr-%d", time.Now().UnixNano())
	if err := p.PutPeerReportIdentity(ctx, reportID, "ENC(BLOB)"); err != nil {
		t.Fatalf("put: %v", err)
	}
	got, found, err := p.GetPeerReportIdentity(ctx, reportID, "usr-bk", "discipline")
	if err != nil || !found || got != "ENC(BLOB)" {
		t.Fatalf("get = (%q,%v,%v), want the stored ciphertext", got, found, err)
	}
	// Unknown report: not found, no error.
	if _, found, err := p.GetPeerReportIdentity(ctx, "missing", "usr-bk", "discipline"); err != nil || found {
		t.Fatalf("missing = found %v err %v, want false/nil", found, err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM peer_report_identities WHERE report_id = $1`, reportID)
	})
}