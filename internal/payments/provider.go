// Package payments abstracts the virtual-account gateway. The state layer keeps
// intents and the ledger; a Provider only issues the VA number a parent pays to.
package payments

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrInvalidRequest rejects an issue request before it reaches a gateway.
var ErrInvalidRequest = errors.New("permintaan virtual account tidak valid")

// VirtualAccountTTL is how long a VA stays payable, matching the intent TTL in
// the state layer.
const VirtualAccountTTL = 24 * time.Hour

// VARequest is the minimum a gateway needs to issue a virtual account. InvoiceID
// doubles as the idempotency key: retrying the same invoice must not create a
// second payable number.
type VARequest struct {
	InvoiceID string
	StudentID string
	Amount    int64
	ExpiresAt time.Time
}

// VirtualAccount is the issued number. Provider names the gateway so the ledger
// and reconciliation can tell fake sandbox traffic from real money.
type VirtualAccount struct {
	Number    string
	Provider  string
	ExpiresAt time.Time
}

// Provider issues virtual accounts. A real adapter (Xendit, Midtrans, ...) plugs
// in here without touching handlers or state.
type Provider interface {
	Name() string
	CreateVirtualAccount(ctx context.Context, req VARequest) (VirtualAccount, error)
}

// ForName resolves the configured provider. Unknown names fail instead of
// silently falling back, so a production boot cannot issue fake VAs.
func ForName(name string) (Provider, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "fake":
		return NewFake(), nil
	default:
		return nil, fmt.Errorf("provider VA %q belum diimplementasikan", name)
	}
}
