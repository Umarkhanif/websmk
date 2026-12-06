package state

import (
	"strings"
	"testing"
	"time"
)

func TestOfficialLetterUsesSchoolProfileInsteadOfFiction(t *testing.T) {
	doc := map[string]any{}
	head := Letterhead{
		SchoolName: "SMK Uji Profil", NPSN: "12345678", LetterCode: "SMK-UP",
		Address: "Jl. Pendidikan 1", City: "Bandung", Phone: "022123456",
		Email: "info@smk-uji.sch.id", Website: "smk-uji.sch.id",
		HeadmasterName: "Dra. Ani Uji", HeadmasterNIP: "197001012000032001",
	}
	letter := CreateOfficialLetter(doc, "SURAT_KETERANGAN_AKTIF", "Siswa Uji", "Orang Tua", head,
		"rahasia-uji-yang-panjang", time.Date(2027, time.February, 3, 10, 0, 0, 0, time.UTC))

	if number := text(letter["letterNumber"]); !strings.Contains(number, "/SMK-UP/II/2027") {
		t.Fatalf("letter number = %q, want school code, roman month, and year", number)
	}
	if text(letter["signerName"]) != head.HeadmasterName || text(letter["signerNIP"]) != head.HeadmasterNIP {
		t.Fatalf("signer = %q / %q", text(letter["signerName"]), text(letter["signerNIP"]))
	}
	if text(letter["schoolName"]) != head.SchoolName || text(letter["schoolAddress"]) != head.Address {
		t.Fatalf("letterhead was not stored on the letter: %+v", letter)
	}
	if len(text(letter["hmacHash"])) != 32 {
		t.Fatalf("hmac = %q, want 32 hex chars", text(letter["hmacHash"]))
	}
}

func TestSummonLetterUsesGivenLetterhead(t *testing.T) {
	doc := map[string]any{
		"violations": []any{map[string]any{"id": "vio-1", "studentName": "Siswa Uji"}},
	}
	head := Letterhead{SchoolName: "SMK Uji", HeadmasterName: "Kepsek Uji"}
	hash, err := IssueSummonLetter(doc, "vio-1", head, "rahasia-uji", time.Date(2027, time.March, 1, 8, 0, 0, 0, time.UTC))
	if err != nil || hash == "" {
		t.Fatalf("summon = %q, %v", hash, err)
	}
	letter := asMap(asList(doc["officialLetters"])[0])
	if text(letter["letterType"]) != "SURAT_PANGGILAN_ORTU" || text(letter["signerName"]) != head.HeadmasterName {
		t.Fatalf("summon letter = %+v", letter)
	}
}
