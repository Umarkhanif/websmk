// Package pdfgen writes a small one-page A4 PDF for receipts and official
// letters without a PDF dependency. Text uses the built-in Helvetica fonts and
// the verification QR is drawn as vector squares from the QR matrix.
package pdfgen

import (
	"bytes"
	"fmt"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	pageWidth  = 595.28
	pageHeight = 841.89
	margin     = 50.0
)

// Document is the content of a generated PDF. Meta rows are printed as
// "label: value" pairs and paragraphs are wrapped inside the page margin.
type Document struct {
	SchoolName string
	SchoolMeta []string
	Title      string
	Number     string
	Rows       [][2]string
	Paragraphs []string
	// Signature prints at the bottom-left for letters; empty means omitted.
	Signature []string
	Note      string
	// QRData is encoded into a QR printed above the note. Empty means no QR.
	QRData string
}

// Build renders the document as a single-page PDF.
func Build(doc Document) ([]byte, error) {
	var content strings.Builder

	y := pageHeight - margin

	// Letterhead: school name, then address and contact lines.
	writeCentered(&content, y, 16, true, firstNonEmpty(doc.SchoolName, "SEKOLAH"))
	y -= 22
	for _, line := range doc.SchoolMeta {
		if strings.TrimSpace(line) == "" {
			continue
		}
		writeCentered(&content, y, 9, false, line)
		y -= 12
	}
	y -= 6
	content.WriteString("0.776 0.047 0.275 RG 1.2 w 50 ")
	fmt.Fprintf(&content, "%.2f m 545 %.2f l S\n", y, y)
	y -= 34

	writeCentered(&content, y, 14, true, doc.Title)
	y -= 20
	if doc.Number != "" {
		writeCentered(&content, y, 10, false, doc.Number)
		y -= 24
	} else {
		y -= 6
	}

	// Meta rows leave the right column free for the QR.
	valueWidth := 62 // characters, comfortably left of the QR block
	for _, row := range doc.Rows {
		if y < 300 {
			break
		}
		writeText(&content, margin, y, 10, true, row[0])
		lines := wrap(row[1], valueWidth)
		for i, line := range lines {
			writeText(&content, margin+130, y-float64(i)*14, 10, false, line)
		}
		y -= 18 + float64(len(lines)-1)*14
	}

	y -= 12
	for _, paragraph := range doc.Paragraphs {
		for _, line := range wrap(paragraph, 92) {
			if y < 190 {
				break
			}
			writeText(&content, margin, y, 10, false, line)
			y -= 14
		}
		y -= 8
	}

	for i, line := range doc.Signature {
		if strings.TrimSpace(line) == "" {
			continue
		}
		writeText(&content, margin, 175-float64(i)*14, 10, false, line)
	}

	if doc.QRData != "" {
		qr, err := qrcode.New(doc.QRData, qrcode.Medium)
		if err != nil {
			return nil, fmt.Errorf("encode verification QR: %w", err)
		}
		bitmap := qr.Bitmap()
		size := float64(len(bitmap))
		if size == 0 {
			return nil, fmt.Errorf("encode verification QR: empty matrix")
		}
		const qrSide = 118.0
		module := qrSide / size
		x0 := pageWidth - margin - qrSide
		y0 := 118.0
		for row, rowBits := range bitmap {
			for col, dark := range rowBits {
				if !dark {
					continue
				}
				x := x0 + float64(col)*module
				// Bitmap row 0 is the top row, so flip it into PDF space.
				yy := y0 + qrSide - float64(row+1)*module
				fmt.Fprintf(&content, "%.2f %.2f %.2f %.2f re f\n", x, yy, module+0.05, module+0.05)
			}
		}
		writeText(&content, x0, y0-12, 8, false, "Pindai untuk verifikasi")
	}

	if strings.TrimSpace(doc.Note) != "" {
		for i, line := range wrap(doc.Note, 92) {
			if i > 1 {
				break
			}
			writeText(&content, margin, 96-float64(i)*12, 8, false, line)
		}
	}
	writeText(&content, margin, 60, 8, false, "Dokumen ini dibuat oleh sistem WESMK dan sah tanpa tanda tangan basah.")

	return assemble(content.String()), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func writeCentered(content *strings.Builder, y float64, size float64, bold bool, text string) {
	width := float64(len([]rune(text))) * size * 0.5
	x := (pageWidth - width) / 2
	if x < margin {
		x = margin
	}
	writeText(content, x, y, size, bold, text)
}

func writeText(content *strings.Builder, x, y, size float64, bold bool, text string) {
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(content, "BT /%s %.2f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, x, y, escape(text))
}

// winAnsi keeps typographic punctuation readable in the built-in Helvetica
// font, which uses WinAnsiEncoding rather than Unicode.
var winAnsi = map[rune]byte{
	'·': 0xB7, '–': 0x96, '—': 0x97, '’': 0x92, '‘': 0x91,
	'“': 0x93, '”': 0x94, '…': 0x85, '×': 0xD7, 'é': 0xE9,
}

func escape(text string) string {
	var out strings.Builder
	for _, r := range text {
		switch r {
		case '\\', '(', ')':
			out.WriteByte('\\')
			out.WriteRune(r)
		default:
			if mapped, ok := winAnsi[r]; ok {
				out.WriteByte(mapped)
				continue
			}
			if r < 32 || r > 126 {
				out.WriteByte('?')
				continue
			}
			out.WriteRune(r)
		}
	}
	return out.String()
}

func wrap(text string, width int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	lines := make([]string, 0, len(words)/8+1)
	current := words[0]
	for _, word := range words[1:] {
		if len([]rune(current))+1+len([]rune(word)) <= width {
			current += " " + word
			continue
		}
		lines = append(lines, current)
		current = word
	}
	return append(lines, current)
}

// assemble adds the object table and xref so the byte string is a valid PDF.
func assemble(content string) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")

	offsets := make([]int, 7)
	object := func(id int, body string) {
		offsets[id] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, body)
	}

	object(1, "<< /Type /Catalog /Pages 2 0 R >>")
	object(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	object(3, fmt.Sprintf(
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 4 0 R /F2 5 0 R >> >> /Contents 6 0 R >>",
		pageWidth, pageHeight))
	object(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	object(5, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	offsets[6] = buf.Len()
	fmt.Fprintf(&buf, "6 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", len(content), content)

	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 7\n0000000000 65535 f \n")
	for id := 1; id <= 6; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size 7 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return buf.Bytes()
}
