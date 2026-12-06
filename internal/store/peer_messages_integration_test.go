package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

func TestPeerReportThread(t *testing.T) {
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

	reportID := fmt.Sprintf("itest-prm-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM peer_report_messages WHERE report_id = $1`, reportID)
	})

	if err := p.PostPeerReportMessage(ctx, reportID, "REPORTER", "Saya lihat kejadian di kantin"); err != nil {
		t.Fatalf("post reporter: %v", err)
	}
	if err := p.PostPeerReportMessage(ctx, reportID, "BK", "Terima kasih, kami akan menindaklanjuti"); err != nil {
		t.Fatalf("post bk: %v", err)
	}
	msgs, err := p.ListPeerReportMessages(ctx, reportID, "usr-bk", "discipline")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(msgs) != 2 || msgs[0].SenderRole != "REPORTER" || msgs[1].SenderRole != "BK" {
		t.Fatalf("thread = %+v, want 2 ordered messages", msgs)
	}
}