package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wesmk/internal/payments"
	"wesmk/internal/state"
	"wesmk/internal/store"
)

type invoicePayload struct {
	InvoiceID string `json:"invoiceId"`
}

func decodeInvoiceID(w http.ResponseWriter, r *http.Request) (string, bool) {
	var payload invoicePayload
	if !decodeJSON(w, r, &payload) {
		return "", false
	}
	invoiceID := strings.TrimSpace(payload.InvoiceID)
	if invoiceID == "" || len(invoiceID) > 64 {
		writeError(w, http.StatusBadRequest, "ID tagihan tidak valid.")
		return "", false
	}
	return invoiceID, true
}

// handleCreatePaymentIntent issues (or returns) a pending virtual account for
// the caller's own unpaid invoice. It never marks the invoice paid.
func (s *Server) handleCreatePaymentIntent(w http.ResponseWriter, r *http.Request) {
	studentID, ok := studentScopedID(w, r, "student", "parent")
	if !ok {
		return
	}
	invoiceID, ok := decodeInvoiceID(w, r)
	if !ok {
		return
	}
	if !s.allowDomainWrite(w, r, "payment-intent") {
		return
	}

	now := time.Now()
	data, err := s.storeDB.GetState(r.Context())
	if err != nil {
		log.Printf("read state for payment intent failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Gagal membaca data tagihan.")
		return
	}
	if data == nil {
		writeError(w, http.StatusConflict, "Data sekolah belum diinisialisasi di server.")
		return
	}
	doc, err := decodeState(data)
	if err != nil {
		log.Printf("decode state for payment intent failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Format state tidak valid.")
		return
	}

	// Reuse a live intent before calling the gateway, so opening the payment page
	// twice never issues two payable numbers.
	if pending, found := state.PendingPaymentIntent(doc, studentID, invoiceID, now); found {
		writeJSON(w, http.StatusOK, map[string]any{"result": pending})
		return
	}
	amount, err := state.PayableAmount(doc, studentID, invoiceID)
	if err != nil {
		writeStateError(w, err)
		return
	}
	va, err := s.vaProvider.CreateVirtualAccount(r.Context(), payments.VARequest{
		InvoiceID: invoiceID,
		StudentID: studentID,
		Amount:    amount,
		ExpiresAt: now.Add(payments.VirtualAccountTTL),
	})
	if err != nil {
		log.Printf("issue virtual account failed: %v", err)
		writeError(w, http.StatusBadGateway, "Gateway pembayaran sedang tidak tersedia.")
		return
	}

	s.updateState(w, r, func(doc map[string]any) (any, error) {
		return state.CreatePaymentIntentWithVA(doc, studentID, invoiceID, state.VAIssue{
			Number:    va.Number,
			Provider:  va.Provider,
			ExpiresAt: va.ExpiresAt,
		}, now)
	})
}

// handlePaymentCallback is the only production settlement path. Requests must
// carry a fresh timestamp and an HMAC of the raw body, so a leaked intent id is
// not enough to mark an invoice paid.
func (s *Server) handlePaymentCallback(w http.ResponseWriter, r *http.Request) {
	if s.cfg.PaymentWebhookSecret == "" {
		writeError(w, http.StatusServiceUnavailable, "Gateway pembayaran belum dikonfigurasi.")
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<10))
	if err != nil {
		writeError(w, http.StatusBadRequest, "Body callback tidak valid.")
		return
	}
	timestamp := r.Header.Get("X-Wesmk-Timestamp")
	if !validWebhookSignature(s.cfg.PaymentWebhookSecret, timestamp, body, r.Header.Get("X-Wesmk-Signature")) {
		writeError(w, http.StatusUnauthorized, "Tanda tangan callback tidak valid.")
		return
	}

	var payload struct {
		IntentID    string `json:"intentId"`
		ProviderRef string `json:"providerRef"`
		Amount      int64  `json:"amount"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "Body callback tidak valid.")
		return
	}
	intentID := strings.TrimSpace(payload.IntentID)
	providerRef := strings.TrimSpace(payload.ProviderRef)
	if intentID == "" || len(intentID) > 64 || providerRef == "" || len(providerRef) > 128 || payload.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "Data callback tidak valid.")
		return
	}

	now := time.Now()
	audit := store.StateAudit{ActorID: "payment-gateway", Role: "system", Action: "POST /payments/callback"}
	var result state.PaymentResult
	updated, err := s.storeDB.UpdateStateAudited(r.Context(), audit, func(raw json.RawMessage) (json.RawMessage, error) {
		doc, decodeErr := decodeState(raw)
		if decodeErr != nil {
			return nil, decodeErr
		}
		settled, settleErr := state.SettlePaymentIntent(doc, intentID, providerRef, payload.Amount, s.cfg.ReceiptSecret, now)
		if settleErr != nil {
			return nil, settleErr
		}
		result = settled
		return json.Marshal(doc)
	})
	if err != nil {
		// A rejected settlement still moves real money at the gateway, so it has
		// to leave a trace even though the state row is rolled back.
		detail, _ := json.Marshal(map[string]any{
			"intentId": intentID, "providerRef": providerRef,
			"amount": payload.Amount, "reason": err.Error(),
		})
		_ = s.storeDB.RecordStateAudit(r.Context(), store.StateAudit{
			ActorID: "payment-gateway", Role: "system",
			Action: "payment.callback.rejected", Detail: detail,
		})
		writeStateError(w, err)
		return
	}
	s.syncDomainShadow(r.Context(), updated)
	writeJSON(w, http.StatusOK, map[string]any{"result": result})
}

func validWebhookSignature(secret, timestamp string, body []byte, signature string) bool {
	if timestamp == "" || signature == "" {
		return false
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || time.Since(time.Unix(seconds, 0)).Abs() > 5*time.Minute {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))

	return subtle.ConstantTimeCompare([]byte(expected), []byte(strings.ToLower(signature))) == 1
}
