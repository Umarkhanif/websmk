package components

import (
	"context"
	"strings"
	"testing"

	"wesmk/internal/ui"
)

func renderVAPanel(t *testing.T, inv ui.InvoiceView) string {
	t.Helper()
	var buf strings.Builder
	if err := VAPaymentPanel(inv, "csrf-token").Render(context.Background(), &buf); err != nil {
		t.Fatalf("render VA panel: %v", err)
	}
	return buf.String()
}

func TestVAPaymentPanelOffersRequestForUnpaidInvoice(t *testing.T) {
	html := renderVAPanel(t, ui.InvoiceView{ID: "inv-1", Remaining: 200000})
	if !strings.Contains(html, "data-va-request") {
		t.Fatal("unpaid invoice must show the request button")
	}
	if !strings.Contains(html, `data-invoice-id="inv-1"`) {
		t.Fatal("panel must carry the invoice id")
	}
	if !strings.Contains(html, "Rp 200.000") {
		t.Fatal("panel must show the payable amount")
	}
	if !strings.Contains(html, "data-va-instructions hidden") {
		t.Fatal("instructions must stay hidden until a VA exists")
	}
}

func TestVAPaymentPanelRendersExistingNumber(t *testing.T) {
	html := renderVAPanel(t, ui.InvoiceView{ID: "inv-2", Remaining: 150000, VANumber: "880800000001", Provider: "fake"})
	if strings.Contains(html, "data-va-request") {
		t.Fatal("an existing VA must not offer another request")
	}
	if !strings.Contains(html, "880800000001") {
		t.Fatal("panel must render the stored VA number")
	}
	if strings.Contains(html, "data-va-instructions hidden") {
		t.Fatal("instructions must be visible when a VA exists")
	}
}

func TestVAPaymentPanelHidesPaidInvoice(t *testing.T) {
	html := renderVAPanel(t, ui.InvoiceView{ID: "inv-3", Remaining: 0, IsPaid: true})
	if strings.Contains(html, "data-va-payment") {
		t.Fatal("paid invoice must not show a payment panel")
	}
}
