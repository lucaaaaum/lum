package documents

import (
	"slices"
	"strings"
	"testing"
)

func TestTheDefaultPathTemplateParses(t *testing.T) {
	if got := DefaultPathTemplate().String(); got != defaultPathTemplate {
		t.Errorf("DefaultPathTemplate() = %q", got)
	}
}

func TestParsePathTemplateRejects(t *testing.T) {
	tests := map[string]string{
		"":                           "empty",
		"   ":                        "empty",
		"{author}/{title":            "not closed",
		"{author}/{title{year}}":     "not closed",
		"{author}/title}":            "closes no field",
		"{author}/{isbn13}":          "unknown field {isbn13}",
		"/{author}/{title}":          "empty directory",
		"{author}//{title}":          "empty directory",
		"{author}/{title}/":          "empty directory",
		"{author}/../{title}":        `".."`,
		"{author}/Books":             "no field",
		"uncataloged/{title}":        "uncataloged/",
		"{author}/{work}/{title} ({": "not closed",
	}
	for source, want := range tests {
		if _, err := ParsePathTemplate(source); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParsePathTemplate(%q) = %v, want an error about %s", source, err, want)
		}
	}
}

func TestRender(t *testing.T) {
	full := PathValues{
		Author:     "Machado de Assis",
		Authors:    "Machado de Assis",
		Work:       "Dom Casmurro",
		Title:      "Dom Casmurro",
		Subtitle:   "Romance",
		Language:   "pt",
		Publisher:  "Garnier",
		Year:       "1899",
		ISBN:       "9780000000002",
		Translator: "",
	}
	without := func(change func(*PathValues)) PathValues {
		v := full
		change(&v)
		return v
	}
	tests := []struct {
		template string
		values   PathValues
		want     []string
	}{
		{defaultPathTemplate, full, []string{"Machado de Assis", "Dom Casmurro", "Dom Casmurro (pt, Garnier, 1899)"}},
		{defaultPathTemplate, without(func(v *PathValues) { v.Part = "Volume 1. Capitu" }), []string{"Machado de Assis", "Dom Casmurro", "Dom Casmurro. Volume 1. Capitu (pt, Garnier, 1899)"}},
		{defaultPathTemplate, without(func(v *PathValues) { v.Publisher = "" }), []string{"Machado de Assis", "Dom Casmurro", "Dom Casmurro (pt, 1899)"}},
		{defaultPathTemplate, without(func(v *PathValues) { v.Language = "" }), []string{"Machado de Assis", "Dom Casmurro", "Dom Casmurro (Garnier, 1899)"}},
		{defaultPathTemplate, without(func(v *PathValues) { v.Year = "" }), []string{"Machado de Assis", "Dom Casmurro", "Dom Casmurro (pt, Garnier)"}},
		{defaultPathTemplate, without(func(v *PathValues) { v.Language, v.Publisher = "", "" }), []string{"Machado de Assis", "Dom Casmurro", "Dom Casmurro (1899)"}},
		{defaultPathTemplate, without(func(v *PathValues) { v.Language, v.Publisher, v.Year = "", "", "" }), []string{"Machado de Assis", "Dom Casmurro", "Dom Casmurro"}},
		{"{author}/{year} - {title}", full, []string{"Machado de Assis", "1899 - Dom Casmurro"}},
		{"{author}/{year} - {title}", without(func(v *PathValues) { v.Year = "" }), []string{"Machado de Assis", "Dom Casmurro"}},
		{"{title} - {subtitle} [{isbn}]", full, []string{"Dom Casmurro - Romance [9780000000002]"}},
		{"{title} - {subtitle} [{isbn}]", without(func(v *PathValues) { v.Subtitle, v.ISBN = "", "" }), []string{"Dom Casmurro"}},
		{"{translator}/{title}", full, []string{"", "Dom Casmurro"}},
		{"{year} {title}", without(func(v *PathValues) { v.Year = "-0350" }), []string{"-0350 Dom Casmurro"}},
		{"{author}/{title}", without(func(v *PathValues) { v.Author, v.Title = "AC/DC", `Back\Black` }), []string{"AC_DC", "Back_Black"}},
	}
	for _, tt := range tests {
		template, err := ParsePathTemplate(tt.template)
		if err != nil {
			t.Fatalf("ParsePathTemplate(%q): %v", tt.template, err)
		}
		if got := template.Render(tt.values); !slices.Equal(got, tt.want) {
			t.Errorf("%q.Render(%+v) = %q, want %q", tt.template, tt.values, got, tt.want)
		}
	}
}
