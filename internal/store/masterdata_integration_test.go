package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"wesmk/internal/db"
)

func TestRolloverStudentsPromotesAndGraduatesAtomically(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	service := NewPostgres(pool)
	suffix := time.Now().UnixNano() % 1_000_000
	previous, hadPrevious := service.ActiveAcademicYear(ctx)
	year, err := service.CreateAcademicYear(ctx,
		fmt.Sprintf("%04d/%04d", 3000+suffix%900, 3001+suffix%900), "Ganjil",
		time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 12, 31, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("create target year: %v", err)
	}

	classX, err := service.CreateClassroom(ctx, fmt.Sprintf("X Rollover %d", suffix), 10, "TKJ", "")
	if err != nil {
		t.Fatalf("create X: %v", err)
	}
	classXI, err := service.CreateClassroom(ctx, fmt.Sprintf("XI Rollover %d", suffix), 11, "TKJ", "")
	if err != nil {
		t.Fatalf("create XI: %v", err)
	}
	classXII, err := service.CreateClassroom(ctx, fmt.Sprintf("XII Rollover %d", suffix), 12, "TKJ", "")
	if err != nil {
		t.Fatalf("create XII: %v", err)
	}

	students := []struct {
		userID, appID string
		nisn          string
		classID       string
		className     string
	}{
		{fmt.Sprintf("usr-roll-x-%d", suffix), fmt.Sprintf("roll-x-%d", suffix), fmt.Sprintf("%010d", suffix), classX.ID, classX.Name},
		{fmt.Sprintf("usr-roll-xi-%d", suffix), fmt.Sprintf("roll-xi-%d", suffix), fmt.Sprintf("%010d", suffix+1), classXI.ID, classXI.Name},
		{fmt.Sprintf("usr-roll-xii-%d", suffix), fmt.Sprintf("roll-xii-%d", suffix), fmt.Sprintf("%010d", suffix+2), classXII.ID, classXII.Name},
	}
	t.Cleanup(func() {
		cleanupCtx := context.Background()
		for _, student := range students {
			_, _ = pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, student.userID)
		}
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM classrooms WHERE id IN ($1::uuid, $2::uuid, $3::uuid)`, classX.ID, classXI.ID, classXII.ID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM academic_years WHERE id = $1::uuid`, year.ID)
		if hadPrevious {
			_, _ = pool.Exec(cleanupCtx, `UPDATE academic_years SET is_active = FALSE WHERE is_active`)
			_, _ = pool.Exec(cleanupCtx, `UPDATE academic_years SET is_active = TRUE WHERE id = $1::uuid`, previous.ID)
		}
	})

	for _, student := range students {
		if _, err := pool.Exec(ctx, `
			INSERT INTO users (id, identifier, full_name, role, password_hash, is_active)
			VALUES ($1, $2, 'Siswa Rollover', 'student', 'x', TRUE)
		`, student.userID, student.nisn); err != nil {
			t.Fatalf("insert student user: %v", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO students (app_id, user_id, nisn, full_name, classroom_id, classroom_name, major_code)
			VALUES ($1, $2, $3, 'Siswa Rollover', $4::uuid, $5, 'TKJ')
		`, student.appID, student.userID, student.nisn, student.classID, student.className); err != nil {
			t.Fatalf("insert student: %v", err)
		}
	}

	if _, err := service.RolloverStudents(ctx, year.ID, []RolloverMove{{FromClassID: classX.ID, ToClassID: classX.ID}}, nil); err == nil {
		t.Fatal("rollover into the same class should fail")
	}
	if active, ok := service.ActiveAcademicYear(ctx); hadPrevious && (!ok || active.ID != previous.ID) {
		t.Fatal("failed rollover must not activate the target year")
	}

	result, err := service.RolloverStudents(ctx, year.ID, []RolloverMove{
		{FromClassID: classX.ID, ToClassID: classXI.ID},
		{FromClassID: classXI.ID, ToClassID: classXII.ID},
	}, []string{classXII.ID})
	if err != nil {
		t.Fatalf("rollover: %v", err)
	}
	if result.MovedStudents != 2 || result.GraduatedStudents != 1 {
		t.Fatalf("rollover result = %+v, want 2 moved and 1 graduated", result)
	}

	var promotedName string
	if err := pool.QueryRow(ctx, `SELECT classroom_name FROM students WHERE app_id = $1`, students[0].appID).Scan(&promotedName); err != nil {
		t.Fatalf("read promoted student: %v", err)
	}
	if promotedName != classXI.Name {
		t.Fatalf("promoted classroom = %q, want %q", promotedName, classXI.Name)
	}
	var finalName string
	if err := pool.QueryRow(ctx, `SELECT classroom_name FROM students WHERE app_id = $1`, students[1].appID).Scan(&finalName); err != nil {
		t.Fatalf("read final-year student: %v", err)
	}
	if finalName != classXII.Name {
		t.Fatalf("final-year classroom = %q, want %q", finalName, classXII.Name)
	}
	var alumni bool
	if err := pool.QueryRow(ctx, `SELECT is_alumni FROM students WHERE app_id = $1`, students[2].appID).Scan(&alumni); err != nil {
		t.Fatalf("read graduate: %v", err)
	}
	if !alumni {
		t.Fatal("grade 12 student should be an alumni")
	}
	if active, ok := service.ActiveAcademicYear(ctx); !ok || active.ID != year.ID {
		t.Fatalf("active year = %+v, want target %s", active, year.ID)
	}
}

func TestMajorAndSubjectMasterDataStaysConnected(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	service := NewPostgres(pool)
	suffix := time.Now().UnixNano() % 1_000_000
	majorCode := fmt.Sprintf("UJI%d", suffix)
	major, err := service.CreateMajor(ctx, majorCode, "Jurusan Uji")
	if err != nil {
		t.Fatalf("create major: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM vocational_majors WHERE id = $1::uuid`, major.ID)
	})

	class, err := service.CreateClassroom(ctx, fmt.Sprintf("X Uji Major %d", suffix), 10, major.Code, "")
	if err != nil {
		t.Fatalf("create classroom: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM classrooms WHERE id = $1::uuid`, class.ID) })

	if err := service.DeleteMajor(ctx, major.ID); !errors.Is(err, ErrMasterDataInUse) {
		t.Fatalf("delete major in use = %v, want ErrMasterDataInUse", err)
	}

	newCode := majorCode + "A"
	if _, err := service.UpdateMajor(ctx, major.ID, newCode, "Jurusan Uji Baru"); err != nil {
		t.Fatalf("update major: %v", err)
	}
	updatedClass, err := service.ClassroomByID(ctx, class.ID)
	if err != nil {
		t.Fatalf("reload classroom: %v", err)
	}
	if updatedClass.MajorCode != newCode || updatedClass.MajorName != "Jurusan Uji Baru" {
		t.Fatalf("classroom after major rename = %+v", updatedClass)
	}

	subjectCode := fmt.Sprintf("MPL%d", suffix)
	subject, err := service.CreateSubject(ctx, subjectCode, "Mapel Uji")
	if err != nil {
		t.Fatalf("create subject: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM subjects WHERE id = $1::uuid`, subject.ID) })
	if err := service.DeleteSubject(ctx, subject.ID); err != nil {
		t.Fatalf("delete unused subject: %v", err)
	}
	subject, err = service.CreateSubject(ctx, subjectCode, "Mapel Uji")
	if err != nil {
		t.Fatalf("recreate subject: %v", err)
	}

	if err := service.CreateSchedule(ctx, class.ID, subjectCode, "", 1, "07:00", "08:30", "Lab Uji"); err != nil {
		t.Fatalf("create schedule: %v", err)
	}
	if err := service.CreateSchedule(ctx, class.ID, "TIDAK-ADA", "", 1, "09:00", "10:00", ""); !errors.Is(err, ErrInvalidMasterData) {
		t.Fatalf("schedule with unknown subject = %v, want ErrInvalidMasterData", err)
	}
	if err := service.DeleteSubject(ctx, subject.ID); !errors.Is(err, ErrMasterDataInUse) {
		t.Fatalf("delete subject in use = %v, want ErrMasterDataInUse", err)
	}
	renamedSubject := subjectCode + "B"
	if _, err := service.UpdateSubject(ctx, subject.ID, renamedSubject, "Mapel Uji Baru"); err != nil {
		t.Fatalf("update subject: %v", err)
	}
	schedules, err := service.ListSchedules(ctx)
	if err != nil {
		t.Fatalf("list schedules: %v", err)
	}
	found := false
	for _, schedule := range schedules {
		if schedule.ClassroomID == class.ID {
			found = true
			if schedule.SubjectID != renamedSubject {
				t.Fatalf("schedule subject = %q, want %q", schedule.SubjectID, renamedSubject)
			}
			if err := service.DeleteSchedule(ctx, schedule.ID); err != nil {
				t.Fatalf("delete schedule: %v", err)
			}
		}
	}
	if !found {
		t.Fatal("schedule not found after subject rename")
	}
}

func TestSchoolProfileRoundTrip(t *testing.T) {
	dsn := os.Getenv("WESMK_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WESMK_TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	service := NewPostgres(pool)

	if _, err := service.UpdateSchoolProfile(ctx, SchoolProfile{Name: "SMK Uji"}); !errors.Is(err, ErrInvalidMasterData) {
		t.Fatalf("profile without headmaster = %v, want ErrInvalidMasterData", err)
	}
	saved, err := service.UpdateSchoolProfile(ctx, SchoolProfile{
		Name: "SMK Uji Profil", NPSN: "12345678", LetterCode: "smk-up",
		Address: "Jl. Pendidikan 1", City: "Bandung", Phone: "022123456",
		Email: "info@smk-uji.sch.id", Website: "smk-uji.sch.id",
		HeadmasterName: "Dra. Ani Uji", HeadmasterNIP: "197001012000032001",
	})
	if err != nil {
		t.Fatalf("save profile: %v", err)
	}
	if saved.LetterCode != "SMK-UP" || !saved.LetterReady() {
		t.Fatalf("saved profile = %+v", saved)
	}
	loaded, err := service.SchoolProfile(ctx)
	if err != nil || loaded.HeadmasterName != "Dra. Ani Uji" || loaded.NPSN != "12345678" {
		t.Fatalf("loaded profile = %+v, %v", loaded, err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `UPDATE school_profiles SET name = '', headmaster_name = '' WHERE id = 1`)
	})
}
