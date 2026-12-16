package catalog

import "testing"

func TestMatchKey(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Machado de Assis", "machado de assis"},
		{"  MACHADO   de Assís ", "machado de assis"},
		{"Assis, Machado de", "assis machado de"},
		{"J.R.R. Tolkien", "j r r tolkien"},
		{"J. R. R. Tolkien", "j r r tolkien"},
		{"Sem título", "sem titulo"},
		{"Straße", "strasse"},
		{"writer_of_preface", "writer of preface"},
		{"Лев Толстой", "лев толстои"},
		{"", ""},
		{"...", ""},
	}
	for _, tt := range tests {
		if got := MatchKey(tt.in); got != tt.want {
			t.Errorf("MatchKey(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
