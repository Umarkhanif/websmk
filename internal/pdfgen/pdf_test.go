package pdfgen

import (
	"bytes"
	"strings"
	"testing"
)

func TestBuildProducesPDFWithQR(t *testing.T) {
	pdf, err := Build(Document{
		SchoolName: "SMK Negeri 1 Rekayasa",
		SchoolMeta: []string{"Jl. Pendidikan 1", "NPSN 12345678"},
		Title:      "KWITANSI PEMBAYARAN",
		Number:     "KWT-CASH-20261206-ab",
		Rows: [][2]string{
			{"Siswa", "Budi Santoso"},
			{"Nominal", "Rp 350.000"},
		},
		Paragraphs: []string{"Pembayaran SPP periode Desember 2026."},
		Note:       "Verifikasi: https://sekolah.example/verify?q=abc",
		QRData:     "https://sekolah.example/verify?q=abc",
	})
	if err != nil {
		t.Fatalf("build PDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) {
		t.Fatal("missing PDF header")
	}
	if !bytes.HasSuffix(bytes.TrimSpace(pdf), []byte("%%EOF")) {
		t.Fatal("missing PDF trailer")
	}
	if !bytes.Contains(pdf, []byte("KWITANSI PEMBAYARAN")) {
		t.Fatal("title missing from PDF content")
	}
	if !bytes.Contains(pdf, []byte("xref")) {
		t.Fatal("missing xref table")
	}
	// The QR block adds many filled rectangles; a PDF without them would be
	// much shorter and would fail the verification requirement.
	if count := strings.Count(string(pdf), " re f\n"); count < 30 {
		t.Fatalf("QR rectangles = %d, want a dense QR matrix", count)
	}
}

func TestBuildEscapesParentheses(t *testing.T) {
	pdf, err := Build(Document{Title: "Kwitansi (uji)", Number: `KWT/2026/(01)`})
	if err != nil {
		t.Fatalf("build PDF: %v", err)
	}
	if !bytes.Contains(pdf, []byte(`Kwitansi \(uji\)`)) {
		t.Fatal("parentheses were not escaped for PDF text")
	}
}
