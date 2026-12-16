package documents

import (
	"reflect"
	"testing"
)

func marc(codes ...string) []Role {
	roles := make([]Role, len(codes))
	for i, code := range codes {
		roles[i] = Role{Value: code, Scheme: RelatorScheme}
	}
	return roles
}

func TestCleanContributors(t *testing.T) {
	tests := []struct {
		name string
		in   []Contributor
		want []Contributor
	}{
		{
			name: "declared role wins over creator",
			in:   []Contributor{{Name: "Ada Lovelace", Roles: []Role{{Value: " TRL "}}, Creator: true}},
			want: []Contributor{{Name: "Ada Lovelace", Roles: marc("trl"), Creator: true}},
		},
		{
			name: "every declared role is kept",
			in:   []Contributor{{Name: "Ziraldo", Roles: []Role{{Value: "aut", Scheme: RelatorScheme}, {Value: "ill", Scheme: RelatorScheme}}, Creator: true}},
			want: []Contributor{{Name: "Ziraldo", Roles: marc("aut", "ill"), Creator: true}},
		},
		{
			name: "role written out is read as its code",
			in:   []Contributor{{Name: "Ada Lovelace", Roles: []Role{{Value: "Translator"}}}},
			want: []Contributor{{Name: "Ada Lovelace", Roles: marc("trl")}},
		},
		{
			name: "role from another scheme counts as undeclared",
			in:   []Contributor{{Name: "Machado de Assis", Roles: []Role{{Value: "A01", Scheme: "onix:codelist17"}}, Creator: true}},
			want: []Contributor{{Name: "Machado de Assis", Roles: marc("aut"), Creator: true}},
		},
		{
			name: "role that is no relator counts as undeclared",
			in:   []Contributor{{Name: "Charles Babbage", Roles: []Role{{Value: "Ilustrador"}}}},
			want: []Contributor{{Name: "Charles Babbage", Roles: marc("ctb")}},
		},
		{
			name: "creator without role is the author",
			in:   []Contributor{{Name: "Machado de Assis", Creator: true}},
			want: []Contributor{{Name: "Machado de Assis", Roles: marc("aut"), Creator: true}},
		},
		{
			name: "contributor without role is an unspecified contributor",
			in:   []Contributor{{Name: "Charles Babbage"}},
			want: []Contributor{{Name: "Charles Babbage", Roles: marc("ctb")}},
		},
		{
			name: "same name in the same element is kept once with its roles merged",
			in: []Contributor{
				{Name: "Machado de Assis", Creator: true},
				{Name: "machado  de assís", Roles: []Role{{Value: "aut"}, {Value: "ill"}}, Creator: true},
			},
			want: []Contributor{{Name: "Machado de Assis", Roles: marc("aut", "ill"), Creator: true}},
		},
		{
			name: "same name in both elements is kept for each",
			in: []Contributor{
				{Name: "Machado de Assis", Creator: true},
				{Name: "Machado de Assis"},
			},
			want: []Contributor{
				{Name: "Machado de Assis", Roles: marc("aut"), Creator: true},
				{Name: "Machado de Assis", Roles: marc("ctb")},
			},
		},
		{
			name: "software is dropped",
			in: []Contributor{
				{Name: "calibre (7.4.0) [https://calibre-ebook.com]", Roles: []Role{{Value: "bkp"}}},
				{Name: "Sigil", Roles: []Role{{Value: "ctb"}}},
				{Name: "Calibrea Editorial", Roles: []Role{{Value: "bkp"}}},
			},
			want: []Contributor{{Name: "Calibrea Editorial", Roles: marc("bkp")}},
		},
		{
			name: "placeholder and blank names are dropped",
			in: []Contributor{
				{Name: "Unknown", Creator: true},
				{Name: "autor  desconhecido", Creator: true},
				{Name: "  ", Creator: true},
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanContributors(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestCleanText(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"  Dom   Casmurro ", "Dom Casmurro"},
		{"Unknown", ""},
		{"UNTITLED", ""},
		{"Sem titulo", ""},
		{"Anonymous", ""},
		{"Unknown Pleasures", "Unknown Pleasures"},
	}
	for _, tt := range tests {
		if got := cleanText(tt.in); got != tt.want {
			t.Errorf("cleanText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
