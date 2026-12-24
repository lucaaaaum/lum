package documents

import (
	"reflect"
	"testing"
)

func TestCompleteFromFile(t *testing.T) {
	author := Contributor{Name: "Machado de Assis", Roles: []Role{{Value: "aut"}}, Creator: true}
	translator := Contributor{Name: "Helen Caldwell", Roles: []Role{{Value: "aut"}, {Value: "trl"}}}
	file := Metadata{
		Titles:       []string{"scan_001"},
		Subtitle:     "Scanned",
		Contributors: []Contributor{author, translator},
		Languages:    []string{"en"},
		Publisher:    "Noonday",
		Identifiers:  []Identifier{{"isbn", "9780000000002"}},
		Description:  "Bento tells of Capitu.",
	}

	t.Run("another edition gives only what is about the text", func(t *testing.T) {
		chosen := Metadata{Titles: []string{"Dom Casmurro"}, Identifiers: []Identifier{{"open_library", "OL1M"}}}
		chosen.CompleteFromFile(file)
		want := Metadata{
			Titles:            []string{"Dom Casmurro"},
			Identifiers:       []Identifier{{"open_library", "OL1M"}},
			Languages:         []string{"en"},
			Description:       "Bento tells of Capitu.",
			DescriptionSource: DescriptionFromFile,
		}
		if !reflect.DeepEqual(chosen, want) {
			t.Errorf("completed to %+v, want %+v", chosen, want)
		}
	})

	t.Run("the same edition gives all that is missing", func(t *testing.T) {
		chosen := Metadata{
			Titles:       []string{"Dom Casmurro"},
			Contributors: []Contributor{author},
			Languages:    []string{"pt"},
			Description:  "A novel.",
			Identifiers:  []Identifier{{"open_library", "OL1M"}, {"isbn", "9780000000002"}},
		}
		chosen.CompleteFromFile(file)
		credited := Contributor{Name: "Helen Caldwell", Roles: []Role{{Value: "trl"}}}
		if chosen.GetTitle() != "Dom Casmurro" || chosen.Languages[0] != "pt" || chosen.Description != "A novel." {
			t.Errorf("completed to %+v, want what was chosen kept", chosen)
		}
		if chosen.Publisher != "Noonday" || !reflect.DeepEqual(chosen.Contributors, []Contributor{author, credited}) {
			t.Errorf("completed to %+v, want the file's publisher and translator", chosen)
		}
		if len(file.Contributors[1].Roles) != 2 {
			t.Error("the file's metadata was changed")
		}
	})
}
