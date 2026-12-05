package state

import (
	"errors"
	"testing"
	"time"
)

func pklCheckinDoc() map[string]any {
	return map[string]any{
		"students": []any{
			map[string]any{"id": "std-1", "fullName": "Budi"},
			map[string]any{"id": "std-2", "fullName": "Sari"},
		},
		"pklPlacements": []any{
			map[string]any{"id": "pkl-1", "studentId": "std-1", "companyName": "PT A", "gpsLat": -6.2, "gpsLng": 106.8, "radiusMeters": 100},
			map[string]any{"id": "pkl-2", "studentId": "std-2", "companyName": "PT B", "gpsLat": -6.4, "gpsLng": 107.4, "radiusMeters": 50},
		},
		"pklAttendanceLogs": []any{},
	}
}

func TestAddPklCheckinRejectsMissingCoordinates(t *testing.T) {
	for _, coords := range [][2]float64{{0, 0}, {91, 106.8}, {-6.2, 181}} {
		doc := pklCheckinDoc()
		err := AddPklCheckin(doc, "std-1", coords[0], coords[1], time.Now())
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("coords %v: error = %v, want ErrInvalid", coords, err)
		}
		if got := len(asList(doc["pklAttendanceLogs"])); got != 0 {
			t.Fatalf("coords %v: wrote %d logs, want none", coords, got)
		}
	}
}

func TestAddPklCheckinCalculatesDistanceServerSide(t *testing.T) {
	doc := pklCheckinDoc()
	now := time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC)

	if err := AddPklCheckin(doc, "std-1", -6.2001, 106.8001, now); err != nil {
		t.Fatalf("check-in: %v", err)
	}
	log := asMap(asList(doc["pklAttendanceLogs"])[0])
	if status := text(log["geofenceStatus"]); status != "VALID_IN_RADIUS" {
		t.Fatalf("status = %q, want VALID_IN_RADIUS", status)
	}
	if dist, _ := number(log["distanceMeters"]); dist <= 0 || dist > 100 {
		t.Fatalf("distance = %v, want a server-calculated value within 100m", dist)
	}
	if exif, _ := log["exifVerified"].(bool); exif {
		t.Fatal("EXIF must not be claimed without verification")
	}
	if _, exists := log["selfiePreviewUrl"]; exists {
		t.Fatal("a check-in must not invent a selfie image")
	}
	if id := text(log["placementId"]); id != "pkl-1" {
		t.Fatalf("placementId = %q, want pkl-1", id)
	}
}

func TestAddPklCheckinUsesTheStudentsOwnPlacement(t *testing.T) {
	doc := pklCheckinDoc()

	if err := AddPklCheckin(doc, "std-2", -6.4001, 107.4001, time.Now()); err != nil {
		t.Fatalf("check-in: %v", err)
	}
	log := asMap(asList(doc["pklAttendanceLogs"])[0])
	if company := text(log["companyName"]); company != "PT B" {
		t.Fatalf("company = %q, want the student's own placement PT B", company)
	}
}

func TestAddPklCheckinFlagsOutsideGeofence(t *testing.T) {
	doc := pklCheckinDoc()

	if err := AddPklCheckin(doc, "std-1", -6.3, 106.9, time.Now()); err != nil {
		t.Fatalf("check-in: %v", err)
	}
	log := asMap(asList(doc["pklAttendanceLogs"])[0])
	if status := text(log["geofenceStatus"]); status != "OUT_OF_GEOFENCE" {
		t.Fatalf("status = %q, want OUT_OF_GEOFENCE", status)
	}
}

func TestAddPklCheckinRefusesUnmappedPlacement(t *testing.T) {
	doc := pklCheckinDoc()
	doc["pklPlacements"] = []any{
		map[string]any{"id": "pkl-1", "companyName": "PT A", "gpsLat": -6.2, "gpsLng": 106.8},
		map[string]any{"id": "pkl-2", "companyName": "PT B", "gpsLat": -6.4, "gpsLng": 107.4},
	}

	if err := AddPklCheckin(doc, "std-1", -6.2001, 106.8001, time.Now()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable for an ambiguous placement", err)
	}
}

func TestMergeOwnedRejectsClientPklAttendance(t *testing.T) {
	existing := mustDoc(t, `{
		"students": [{"id": "std-1", "fullName": "Budi"}],
		"pklAttendanceLogs": []
	}`)
	incoming := mustDoc(t, `{
		"pklAttendanceLogs": [{
			"id": "fake-1", "studentId": "std-1", "companyName": "PT Palsu",
			"geofenceStatus": "VALID_IN_RADIUS", "distanceMeters": 0, "exifVerified": true
		}]
	}`)

	merged, err := MergeOwned(existing, incoming, Access{Role: "student", StudentID: "std-1"})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if got := len(asList(merged["pklAttendanceLogs"])); got != 0 {
		t.Fatalf("client pkl logs accepted: %d entries", got)
	}
}
