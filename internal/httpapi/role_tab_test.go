package httpapi

import "testing"

// roleTabExists decides whether /<role>/<tab> renders the portal or the 404 page.
// Piket and headmaster used to be missing from the map, so every unknown tab
// rendered an empty-looking portal page instead of a 404.
func TestRoleTabExistsCoversEveryPortal(t *testing.T) {
	cases := []struct {
		role string
		tab  string
		want bool
	}{
		{"piket", "dashboard", true},
		{"piket", "laporan-palsu", false},
		{"headmaster", "executive", true},
		{"headmaster", "keuangan-palsu", false},
		{"student", "dashboard", true},
		{"student", "tab-asing", false},
		{"teacher", "question-bank", true},
		{"teacher", "tab-asing", false},
	}
	for _, tc := range cases {
		if got := roleTabExists(tc.role, tc.tab); got != tc.want {
			t.Fatalf("roleTabExists(%q, %q) = %v, want %v", tc.role, tc.tab, got, tc.want)
		}
	}
}
