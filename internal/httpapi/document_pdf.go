package httpapi

import (
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"wesmk/internal/pdfgen"
	"wesmk/internal/ui"
)

// pdfSchoolMeta is the letterhead used by PDFs. The school profile table is the
// source of truth; the environment name is only a fallback when it is missing.
func (s *Server) pdfSchoolMeta(r *http.Request) (string, []string) {
	name := ui.SchoolName()
	meta := []string{}
	if s.storeDB != nil {
		if profile, err := s.storeDB.SchoolProfile(r.Context()); err == nil && strings.TrimSpace(profile.Name) != "" {
			name = profile.Name
			if profile.NPSN != "" {
				meta = append(meta, "NPSN "+profile.NPSN)
			}
			if profile.Address != "" {
				meta = append(meta, profile.Address+(citySuffix(profile.City)))
			}
			contact := strings.Join(nonEmpty(profile.Phone, profile.Email, profile.Website), " · ")
			if contact != "" {
				meta = append(meta, contact)
			}
		} else if err != nil {
			log.Printf("pdf school profile: %v", err)
		}
	}
	return name, meta
}

func citySuffix(city string) string {
	if strings.TrimSpace(city) == "" {
		return ""
	}
	return " · " + city
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, value)
		}
	}
	return out
}

// documentBaseURL builds the absolute verification link printed in the QR. It
// follows the request host so a LAN deployment still produces a scannable URL.
func documentBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))); forwarded == "https" || forwarded == "http" {
		scheme = forwarded
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		return ""
	}
	return scheme + "://" + host
}

func receiptTxLabel(txType string) string {
	switch strings.ToUpper(strings.TrimSpace(txType)) {
	case "PAYMENT_CASH":
		return "Pembayaran tunai"
	case "PAYMENT_VA":
		return "Pembayaran virtual account"
	case "REVERSAL_VOID":
		return "Pembatalan / pengembalian"
	default:
		return txType
	}
}

// handleReceiptPDF renders one immutable ledger entry as a receipt. Only the
// owner of the invoice (student/parent) or finance staff may download it; the
// PDF is rebuilt from the ledger, never from client input.
func (s *Server) handleReceiptPDF(w http.ResponseWriter, r *http.Request) {
	authVal, ok := requireWebRole(w, r, "student", "parent", "treasurer", "headmaster", "admin_tu", "developer")
	if !ok {
		return
	}
	raw, err := s.storeDB.GetState(r.Context())
	if err != nil || raw == nil {
		http.NotFound(w, r)
		return
	}
	doc, err := decodeState(raw)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	receiptID := r.PathValue("id")
	var entry map[string]any
	for _, item := range asMapSlice(doc["ledger"]) {
		if strVal(item, "id") == receiptID {
			entry = item
			break
		}
	}
	if entry == nil {
		http.NotFound(w, r)
		return
	}

	invoice := invoiceByID(doc, strVal(entry, "invoiceId"))
	if authVal.user.Role == "student" || authVal.user.Role == "parent" {
		if invoice == nil || strVal(invoice, "studentId") != authVal.user.StudentProfileID {
			writeError(w, http.StatusForbidden, "Kwitansi ini bukan milik akun Anda.")
			return
		}
	}

	schoolName, schoolMeta := s.pdfSchoolMeta(r)
	amount := intVal(entry, "amountDelta")
	verifyCode := strVal(entry, "signatureHmac")
	if verifyCode == "" {
		verifyCode = strVal(entry, "receiptNumber")
	}
	verifyURL := strings.TrimRight(documentBaseURL(r), "/") + "/verify?q=" + url.QueryEscape(verifyCode)

	rows := [][2]string{
		{"No. Kwitansi", strVal(entry, "receiptNumber")},
		{"Nama Siswa", strVal(entry, "studentName")},
		{"Jenis", receiptTxLabel(strVal(entry, "txType"))},
		{"Nominal", ui.FormatRupiah(amount)},
		{"Waktu", ui.FormatDateID(strVal(entry, "createdAt"))},
		{"Petugas / Kanal", strVal(entry, "actorName")},
	}
	if invoice != nil {
		rows = append(rows,
			[2]string{"Tagihan", strVal(invoice, "invoiceNumber")},
			[2]string{"Periode", strVal(invoice, "periodMonthYear")},
		)
	}

	pdf, err := pdfgen.Build(pdfgen.Document{
		SchoolName: schoolName,
		SchoolMeta: schoolMeta,
		Title:      "KWITANSI PEMBAYARAN",
		Number:     strVal(entry, "receiptNumber"),
		Rows:       rows,
		Paragraphs: []string{
			"Kwitansi ini mencatat pembayaran yang telah dibukukan pada buku kas sekolah. Nominal dan status tagihan mengikuti catatan server yang tidak dapat diubah dari halaman ini.",
		},
		QRData: verifyURL,
		Note:   "Verifikasi keaslian: " + verifyURL,
	})
	if err != nil {
		log.Printf("build receipt pdf: %v", err)
		writeError(w, http.StatusInternalServerError, "Gagal membuat kwitansi PDF.")
		return
	}
	writePDF(w, "kwitansi-"+safeFilePart(strVal(entry, "receiptNumber"))+".pdf", pdf)
}

// handleLetterPDF renders one issued official letter. The letter record already
// holds an immutable snapshot of the school identity and signer, so reprinting
// keeps the original letterhead.
func (s *Server) handleLetterPDF(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireWebRole(w, r, "admin_tu", "headmaster", "developer"); !ok {
		return
	}
	raw, err := s.storeDB.GetState(r.Context())
	if err != nil || raw == nil {
		http.NotFound(w, r)
		return
	}
	doc, err := decodeState(raw)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	letterID := r.PathValue("id")
	var letter map[string]any
	for _, item := range asMapSlice(doc["officialLetters"]) {
		if strVal(item, "id") == letterID {
			letter = item
			break
		}
	}
	if letter == nil {
		http.NotFound(w, r)
		return
	}

	schoolName := strVal(letter, "schoolName")
	if strings.TrimSpace(schoolName) == "" {
		schoolName = ui.SchoolName()
	}
	schoolMeta := make([]string, 0, 4)
	if npsn := strVal(letter, "schoolNPSN"); npsn != "" {
		schoolMeta = append(schoolMeta, "NPSN "+npsn)
	}
	schoolMeta = append(schoolMeta, nonEmpty(
		strVal(letter, "schoolAddress"),
		strings.Join(nonEmpty(strVal(letter, "schoolPhone"), strVal(letter, "schoolEmail")), " · "),
		strVal(letter, "schoolWebsite"),
	)...)
	verifyCode := strVal(letter, "hmacHash")
	verifyURL := strings.TrimRight(documentBaseURL(r), "/") + "/verify?q=" + url.QueryEscape(verifyCode)
	studentName := strVal(letter, "studentName")
	recipient := strVal(letter, "recipient")

	pdf, err := pdfgen.Build(pdfgen.Document{
		SchoolName: schoolName,
		SchoolMeta: schoolMeta,
		Title:      letterTitle(strVal(letter, "letterType")),
		Number:     "Nomor: " + strVal(letter, "letterNumber"),
		Rows: [][2]string{
			{"Tanggal terbit", ui.FormatDateID(strVal(letter, "issueDate"))},
			{"Nama siswa", studentName},
			{"Tujuan", recipient},
		},
		Paragraphs: []string{
			"Dengan hormat, yang bertanda tangan di bawah ini menerangkan bahwa " + studentName +
				" merupakan peserta didik " + schoolName + ".",
			"Surat ini diterbitkan untuk keperluan " + recipient + ". Demikian surat ini dibuat untuk dipergunakan sebagaimana mestinya.",
		},
		Signature: nonEmpty(
			"Kepala Sekolah",
			strVal(letter, "signerName"),
			"NIP. "+strVal(letter, "signerNIP"),
		),
		QRData: verifyURL,
		Note:   "Verifikasi keaslian: " + verifyURL,
	})
	if err != nil {
		log.Printf("build letter pdf: %v", err)
		writeError(w, http.StatusInternalServerError, "Gagal membuat surat PDF.")
		return
	}
	writePDF(w, "surat-"+safeFilePart(strVal(letter, "letterNumber"))+".pdf", pdf)
}

func letterTitle(letterType string) string {
	switch strings.ToUpper(strings.TrimSpace(letterType)) {
	case "SURAT_PENGANTAR_PKL":
		return "SURAT PENGANTAR PRAKTIK KERJA LAPANGAN"
	case "SURAT_KETERANGAN_AKTIF":
		return "SURAT KETERANGAN SISWA AKTIF"
	case "SURAT_REKOMENDASI_BEASISWA":
		return "SURAT REKOMENDASI BEASISWA"
	case "SURAT_PANGGILAN_ORTU":
		return "SURAT PANGGILAN ORANG TUA / WALI"
	default:
		return strings.ReplaceAll(strings.ToUpper(strings.TrimSpace(letterType)), "_", " ")
	}
}

func safeFilePart(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "dokumen"
	}
	var out strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			out.WriteRune(r)
		case r == '/', r == ' ':
			out.WriteByte('-')
		}
	}
	if out.Len() == 0 {
		return "dokumen"
	}
	return out.String()
}

func invoiceByID(doc map[string]any, invoiceID string) map[string]any {
	if invoiceID == "" {
		return nil
	}
	for _, item := range asMapSlice(doc["invoices"]) {
		if strVal(item, "id") == invoiceID {
			return item
		}
	}
	return nil
}

func writePDF(w http.ResponseWriter, filename string, data []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}
