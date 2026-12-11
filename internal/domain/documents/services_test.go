package documents

import (
	"reflect"
	"testing"
)

func TestCleanContributors(t *testing.T) {
	tests := []struct {
		name string
		in   []Contributor
		want []Contributor
	}{
		{
			name: "declared role wins over creator",
			in:   []Contributor{{Name: "Ada Lovelace", Role: " TRL ", Creator: true}},
			want: []Contributor{{Name: "Ada Lovelace", Role: "trl", Creator: true}},
		},
		{
			name: "creator without role is the author",
			in:   []Contributor{{Name: "Machado de Assis", Creator: true}},
			want: []Contributor{{Name: "Machado de Assis", Role: "aut", Creator: true}},
		},
		{
			name: "contributor without role is an unspecified contributor",
			in:   []Contributor{{Name: "Charles Babbage"}},
			want: []Contributor{{Name: "Charles Babbage", Role: "ctb"}},
		},
		{
			name: "same name and resulting role is kept once",
			in: []Contributor{
				{Name: "Machado de Assis", Creator: true},
				{Name: "machado  de assis", Role: "aut"},
			},
			want: []Contributor{{Name: "Machado de Assis", Role: "aut", Creator: true}},
		},
		{
			name: "same name with different roles is kept for each",
			in: []Contributor{
				{Name: "Machado de Assis", Creator: true},
				{Name: "Machado de Assis"},
			},
			want: []Contributor{
				{Name: "Machado de Assis", Role: "aut", Creator: true},
				{Name: "Machado de Assis", Role: "ctb"},
			},
		},
		{
			name: "blank name is dropped",
			in:   []Contributor{{Name: "  ", Creator: true}},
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
