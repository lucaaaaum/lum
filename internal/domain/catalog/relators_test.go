package catalog

import "testing"

func TestParseRelator(t *testing.T) {
	tests := []struct {
		role   string
		want   string
		wantOk bool
	}{
		{"aut", "aut", true},
		{" AUT ", "aut", true},
		{"Author", "aut", true},
		{"writer of preface", "wpr", true},
		{"Writer_of_preface", "wpr", true},
		{"Author of afterword, colophon, etc.", "aft", true},
		{"clb", "ctb", true},
		{"dsr", "dsr", true},
		{"A01", "", false},
		{"Ilustrador", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := ParseRelator(tt.role)
		if got != tt.want || ok != tt.wantOk {
			t.Errorf("ParseRelator(%q) = %q, %v; want %q, %v", tt.role, got, ok, tt.want, tt.wantOk)
		}
	}
}
