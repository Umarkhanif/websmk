package payments

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFakeIssuesDeterministicVirtualAccount(t *testing.T) {
	fake := NewFake()
	expires := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	req := VARequest{InvoiceID: "inv-1", StudentID: "std-1", Amount: 350000, ExpiresAt: expires}

	first, err := fake.CreateVirtualAccount(context.Background(), req)
	if err != nil {
		t.Fatalf("create VA: %v", err)
	}
	if len(first.Number) != 16 {
		t.Fatalf("VA number %q, want 16 digits", first.Number)
	}
	if first.Provider != "fake" || !first.ExpiresAt.Equal(expires) {
		t.Fatalf("VA = %+v, want provider fake and the requested expiry", first)
	}

	again, err := fake.CreateVirtualAccount(context.Background(), req)
	if err != nil {
		t.Fatalf("repeat VA: %v", err)
	}
	if again.Number != first.Number {
		t.Fatalf("retry number %q, want the same %q", again.Number, first.Number)
	}

	other, err := fake.CreateVirtualAccount(context.Background(), VARequest{InvoiceID: "inv-2", Amount: 350000})
	if err != nil {
		t.Fatalf("create other VA: %v", err)
	}
	if other.Number == first.Number {
		t.Fatalf("different invoices share VA %q", other.Number)
	}
	if other.ExpiresAt.IsZero() {
		t.Fatal("missing expiry, want a default from the provider")
	}
}

func TestFakeRejectsInvalidRequests(t *testing.T) {
	fake := NewFake()
	for _, req := range []VARequest{
		{InvoiceID: "", Amount: 1000},
		{InvoiceID: "inv-1", Amount: 0},
		{InvoiceID: "inv-1", Amount: -1},
	} {
		if _, err := fake.CreateVirtualAccount(context.Background(), req); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("req %+v error = %v, want ErrInvalidRequest", req, err)
		}
	}
}

func TestForNameResolvesFakeAndRejectsUnknown(t *testing.T) {
	provider, err := ForName("fake")
	if err != nil || provider.Name() != "fake" {
		t.Fatalf("ForName(fake) = %v, %v", provider, err)
	}
	if provider, err := ForName(""); err != nil || provider.Name() != "fake" {
		t.Fatalf("ForName(\"\") = %v, %v", provider, err)
	}
	if _, err := ForName("xendit"); err == nil {
		t.Fatal("unknown provider must fail instead of falling back to fake")
	}
}
