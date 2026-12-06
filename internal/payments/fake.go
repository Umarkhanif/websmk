package payments

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

// Fake is the sandbox provider: it issues a deterministic 16-digit number from
// the invoice id and amount, so retries return the same VA and tests can assert
// on it. It never moves money.
type Fake struct{}

func NewFake() *Fake { return &Fake{} }

func (f *Fake) Name() string { return "fake" }

func (f *Fake) CreateVirtualAccount(ctx context.Context, req VARequest) (VirtualAccount, error) {
	if err := ctx.Err(); err != nil {
		return VirtualAccount{}, err
	}
	if strings.TrimSpace(req.InvoiceID) == "" || req.Amount <= 0 {
		return VirtualAccount{}, ErrInvalidRequest
	}
	expiresAt := req.ExpiresAt
	if expiresAt.IsZero() {
		expiresAt = time.Now().Add(VirtualAccountTTL)
	}
	return VirtualAccount{
		Number:    fakeVANumber(req.InvoiceID, req.Amount),
		Provider:  f.Name(),
		ExpiresAt: expiresAt,
	}, nil
}

// fakeVANumber uses a fixed sandbox BIN (8808) plus 12 digits derived from the
// invoice, mirroring the shape of a real VA number.
func fakeVANumber(invoiceID string, amount int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d", invoiceID, amount)))
	var out strings.Builder
	out.WriteString("8808")
	for i := 0; i < 12; i++ {
		out.WriteByte('0' + sum[i]%10)
	}
	return out.String()
}
