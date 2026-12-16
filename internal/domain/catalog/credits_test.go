package catalog

import "testing"

func TestEveryRoleHasARelatorCode(t *testing.T) {
	for _, value := range WorkRole("").Values() {
		if code := WorkRole(value).RelatorCode(); !IsRelatorCode(code) {
			t.Errorf("work role %q has code %q, not in the relator list", value, code)
		}
	}
	for _, value := range ExpressionRole("").Values() {
		if code := ExpressionRole(value).RelatorCode(); !IsRelatorCode(code) {
			t.Errorf("expression role %q has code %q, not in the relator list", value, code)
		}
	}
	for _, value := range ManifestationRole("").Values() {
		if code := ManifestationRole(value).RelatorCode(); !IsRelatorCode(code) {
			t.Errorf("manifestation role %q has code %q, not in the relator list", value, code)
		}
	}
}

func TestCreditFor(t *testing.T) {
	tests := []struct {
		name          string
		code          string
		creator       bool
		fileHasAuthor bool
		want          Credit
	}{
		{"author", "aut", true, true, Credit{LevelWork, "author", ""}},
		{"author listed as contributor", "aut", false, true, Credit{LevelWork, "author", ""}},
		{"translator", "trl", false, true, Credit{LevelExpression, "translator", ""}},
		{"publisher", "pbl", false, true, Credit{LevelManifestation, "publisher", ""}},
		{"illustrator as creator", "ill", true, true, Credit{LevelWork, "illustrator", ""}},
		{"illustrator as contributor", "ill", false, true, Credit{LevelManifestation, "illustrator", ""}},
		{"artist as contributor", "art", false, true, Credit{LevelManifestation, "contributor", "art"}},
		{"contributor as creator", "ctb", true, true, Credit{LevelWork, "contributor", ""}},
		{"contributor", "ctb", false, true, Credit{LevelManifestation, "contributor", ""}},
		{"editor of an authored text", "edt", false, true, Credit{LevelExpression, "editor", ""}},
		{"editor of an anthology", "edt", true, false, Credit{LevelManifestation, "editor_of_compilation", ""}},
		{"unknown code as creator", "dsr", true, true, Credit{LevelWork, "contributor", "dsr"}},
		{"unknown code as contributor", "bkp", false, true, Credit{LevelManifestation, "contributor", "bkp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CreditFor(tt.code, tt.creator, tt.fileHasAuthor); got != tt.want {
				t.Errorf("CreditFor(%q, %v, %v) = %+v, want %+v", tt.code, tt.creator, tt.fileHasAuthor, got, tt.want)
			}
		})
	}
}
