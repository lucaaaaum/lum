package documents

import (
	"reflect"
	"testing"
)

func TestCleanKeepsOnlyTheVocabulariesTerms(t *testing.T) {
	a := Accessibility{
		AccessModes:           []string{" Textual", "visual", "smell", "textual"},
		AccessModesSufficient: [][]string{{"visual", "textual"}, {"textual", "visual"}, {"smell"}, {" textual "}},
		Features:              []string{"aria", "TableOfContents", "magic"},
		Hazards:               []string{"NONE", "dangerous"},
		Summary:               "  Texto\n com  títulos. ",
		ConformsTo:            []string{" EPUB Accessibility 1.1 - WCAG 2.2 Level AA ", "EPUB Accessibility 1.1 - WCAG 2.2 Level AA", ""},
		CertifiedBy:           " Biblioteca  Nacional ",
	}
	a.Clean()
	want := Accessibility{
		AccessModes:           []string{"textual", "visual"},
		AccessModesSufficient: [][]string{{"textual", "visual"}, {"textual"}},
		Features:              []string{"ARIA", "tableOfContents"},
		Hazards:               []string{"none"},
		Summary:               "Texto com títulos.",
		ConformsTo:            []string{"EPUB Accessibility 1.1 - WCAG 2.2 Level AA"},
		CertifiedBy:           "Biblioteca Nacional",
	}
	if !reflect.DeepEqual(a, want) {
		t.Errorf("Clean =\n%+v\nwant\n%+v", a, want)
	}
}

func TestWaysOfReadingAndHazards(t *testing.T) {
	tests := []struct {
		name                         string
		a                            Accessibility
		withoutSight, audio, noHarms bool
		empty                        bool
	}{
		{"nothing said", Accessibility{}, false, false, false, true},
		{"text alone suffices", Accessibility{AccessModesSufficient: [][]string{{"textual", "visual"}, {"textual"}}}, true, false, false, false},
		{"text needs pictures", Accessibility{AccessModesSufficient: [][]string{{"textual", "visual"}}}, false, false, false, false},
		{"read aloud by a narrator", Accessibility{Features: []string{"synchronizedAudioText"}}, false, true, false, false},
		{"an audiobook", Accessibility{AccessModesSufficient: [][]string{{"auditory"}}}, false, true, false, false},
		{"no hazards at all", Accessibility{Hazards: []string{"none"}}, false, false, true, false},
		{"none of the three", Accessibility{Hazards: []string{"noFlashingHazard", "noMotionSimulationHazard", "noSoundHazard"}}, false, false, true, false},
		{"flashing", Accessibility{Hazards: []string{"flashing", "noSoundHazard"}}, false, false, false, false},
		{"only a summary", Accessibility{Summary: "Sem imagens."}, false, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.ReadableWithoutSight(); got != tt.withoutSight {
				t.Errorf("ReadableWithoutSight = %v, want %v", got, tt.withoutSight)
			}
			if got := tt.a.PrerecordedAudio(); got != tt.audio {
				t.Errorf("PrerecordedAudio = %v, want %v", got, tt.audio)
			}
			if got := tt.a.HazardFree(); got != tt.noHarms {
				t.Errorf("HazardFree = %v, want %v", got, tt.noHarms)
			}
			if got := tt.a.Empty(); got != tt.empty {
				t.Errorf("Empty = %v, want %v", got, tt.empty)
			}
		})
	}
}
