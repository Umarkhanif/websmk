package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
	"wesmk/internal/model"
)

func adminTestStore(t *testing.T) (*Postgres, context.Context, func()) {
	t.Helper()
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(pool.Close)
	return NewPostgres(pool), ctx, cancel
}

func TestUpdateStudentProfileSyncsAccounts(t *testing.T) {
	service, ctx, cancel := adminTestStore(t)
	defer cancel()
	suffix := time.Now().UnixNano()
	studentID := fmt.Sprintf("std-edit-%d", suffix)
	studentUser := fmt.Sprintf("usr-std-edit-%d", suffix)
	parentUser := fmt.Sprintf("usr-prt-edit-%d", suffix)
	nisn := fmt.Sprintf("%010d", suffix%10000000000)
	parentNISN := fmt.Sprintf("%010d", (suffix+1)%10000000000)

	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := service.pool.Exec(ctx, query, args...); err != nil {
			t.Fatalf("exec: %v", err)
		}
	}
	exec(`INSERT INTO users (id, identifier, full_name, role, student_profile_id, password_hash, is_active) VALUES ($1,$2,'Siswa Lama','student',$3,'x',TRUE)`, studentUser, nisn, studentID)
	exec(`INSERT INTO users (id, identifier, full_name, role, phone_wa, student_profile_id, password_hash, is_active) VALUES ($1,$2,'Ayah Lama','parent','081200000000',$3,'x',TRUE)`, parentUser, parentNISN, studentID)
	t.Cleanup(func() {
		_, _ = service.pool.Exec(context.Background(), `DELETE FROM users WHERE id IN ($1,$2)`, studentUser, parentUser)
	})
	exec(`INSERT INTO students (app_id, user_id, nisn, full_name, classroom_name, major_code, parent_name, parent_phone)
		VALUES ($1,$2,$3,'Siswa Lama','X TKJ 1','TKJ','Ayah Lama','081200000000')`, studentID, studentUser, nisn)

	if err := service.UpdateStudentProfile(ctx, studentID, StudentProfileUpdate{
		FullName: "Siswa Baru", ClassroomName: "XI TKJ 1", MajorCode: "TKJ",
		ParentName: "Ayah Baru", ParentPhone: "0813-1111-2222",
	}); err != nil {
		t.Fatalf("update student: %v", err)
	}

	var studentName, classroom, parentName, parentPhone string
	if err := service.pool.QueryRow(ctx, `
		SELECT s.full_name, s.classroom_name, s.parent_name, s.parent_phone FROM students s WHERE s.app_id = $1
	`, studentID).Scan(&studentName, &classroom, &parentName, &parentPhone); err != nil {
		t.Fatalf("read student: %v", err)
	}
	if studentName != "Siswa Baru" || classroom != "XI TKJ 1" || parentName != "Ayah Baru" || parentPhone != "081311112222" {
		t.Fatalf("student not updated: %q %q %q %q", studentName, classroom, parentName, parentPhone)
	}
	var userFullName, parentFullName string
	if err := service.pool.QueryRow(ctx, `SELECT full_name FROM users WHERE id = $1`, studentUser).Scan(&userFullName); err != nil {
		t.Fatalf("read student user: %v", err)
	}
	if err := service.pool.QueryRow(ctx, `SELECT full_name FROM users WHERE id = $1`, parentUser).Scan(&parentFullName); err != nil {
		t.Fatalf("read parent user: %v", err)
	}
	if userFullName != "Siswa Baru" || parentFullName != "Ayah Baru" {
		t.Fatalf("accounts not synced: %q %q", userFullName, parentFullName)
	}

	changed, err := service.SetStudentAccountActive(ctx, studentID, false)
	if err != nil || !changed {
		t.Fatalf("deactivate: %v %v", changed, err)
	}
	var active bool
	if err := service.pool.QueryRow(ctx, `SELECT is_active FROM users WHERE id = $1`, studentUser).Scan(&active); err != nil {
		t.Fatalf("read active: %v", err)
	}
	if active {
		t.Fatal("student account still active")
	}
}

func TestTeacherProfileCreateUpdateAndList(t *testing.T) {
	service, ctx, cancel := adminTestStore(t)
	defer cancel()
	suffix := time.Now().UnixNano()
	userID := fmt.Sprintf("usr-guru-%d", suffix)
	identifier := fmt.Sprintf("NIP-%d", suffix)

	if err := service.CreateTeacherProfile(ctx, model.User{
		ID: userID, Username: identifier, FullName: "Guru Uji", Role: "teacher",
		PhoneWA: "081200000001", PasswordHash: "x", IsActive: true,
	}, "19870001"); err != nil {
		t.Fatalf("create teacher: %v", err)
	}
	t.Cleanup(func() {
		_, _ = service.pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
	})

	profiles, err := service.ListTeacherProfiles(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var found bool
	for _, p := range profiles {
		if p.UserID == userID {
			found = true
			if p.NIP != "19870001" || !p.Active || p.FullName != "Guru Uji" {
				t.Fatalf("unexpected profile: %+v", p)
			}
		}
	}
	if !found {
		t.Fatal("created teacher is not listed")
	}

	changed, err := service.UpdateTeacherProfile(ctx, userID, "Guru Diperbarui", "19870002", "081299999999")
	if err != nil || !changed {
		t.Fatalf("update: %v %v", changed, err)
	}
	profiles, _ = service.ListTeacherProfiles(ctx)
	for _, p := range profiles {
		if p.UserID == userID && (p.FullName != "Guru Diperbarui" || p.NIP != "19870002" || p.Phone != "081299999999") {
			t.Fatalf("profile not updated: %+v", p)
		}
	}

	if err := service.CreateTeacherProfile(ctx, model.User{
		ID: userID + "-dup", Username: identifier, FullName: "Duplikat", Role: "teacher", PasswordHash: "x",
	}, ""); err != ErrAccountExists {
		t.Fatalf("duplicate identifier error = %v, want ErrAccountExists", err)
	}
}
