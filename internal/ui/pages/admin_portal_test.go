package pages

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"wesmk/internal/ui"
)

func TestAdminPortalRendersStudentEditAndTeacherProfiles(t *testing.T) {
	data := ui.AdminTuPortalPage{
		Tab:     "master-data",
		Section: "students",
		StudentRows: []ui.StudentDirectoryView{{
			ID: "std-1", UserID: "usr-1", NISN: "005", FullName: "Budi",
			ClassroomName: "X TKJ 1", ClassroomID: "cls-1", MajorCode: "TKJ",
			ParentName: "Ayah", ParentPhone: "0812", AccountActive: true,
		}},
		Classrooms: []ui.ClassroomView{{ID: "cls-1", Name: "X TKJ 1", MajorCode: "TKJ"}},
	}
	var buf bytes.Buffer
	if err := AdminTuPortal(data).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	html := buf.String()
	for _, want := range []string{"/admin/student/update", "/admin/student/status", "Nonaktifkan Akun", "Budi"} {
		if !strings.Contains(html, want) {
			t.Fatalf("student section missing %q", want)
		}
	}

	data.Section = "accounts"
	data.TeacherProfiles = []ui.TeacherProfileView{{
		UserID: "usr-t", FullName: "Guru Uji", Identifier: "NIP-1", NIP: "1987", Phone: "0813", Active: true,
	}}
	buf.Reset()
	if err := AdminTuPortal(data).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render accounts: %v", err)
	}
	html = buf.String()
	for _, want := range []string{"/admin/teacher/create", "/admin/teacher/update", "Guru Uji"} {
		if !strings.Contains(html, want) {
			t.Fatalf("teacher section missing %q", want)
		}
	}
}

func TestAdminOnboardingChecklistRendersUntilDone(t *testing.T) {
	buf := new(strings.Builder)
	data := ui.AdminTuPortalPage{
		Tab: "master-data", Section: "students",
		Onboarding: []ui.OnboardingStep{
			{Label: "Profil sekolah & kepala sekolah", Done: true, Href: "/admin/master-data?section=profile"},
			{Label: "Jurusan", Detail: "Minimal satu program keahlian", Href: "/admin/master-data?section=classes"},
		},
	}
	if err := AdminTuPortal(data).Render(context.Background(), buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	html := buf.String()
	for _, want := range []string{"Onboarding Admin TU", "Jurusan", "Belum", "Selesai", "section=profile"} {
		if !strings.Contains(html, want) {
			t.Fatalf("onboarding page missing %q", want)
		}
	}

	data.OnboardingDone = true
	buf.Reset()
	if err := AdminTuPortal(data).Render(context.Background(), buf); err != nil {
		t.Fatalf("render done: %v", err)
	}
	if strings.Contains(buf.String(), "Onboarding Admin TU") {
		t.Fatal("checklist should disappear once every step is done")
	}
}
