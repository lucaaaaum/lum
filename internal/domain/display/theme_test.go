package display

import (
	"slices"
	"testing"
)

func TestThemeValues(t *testing.T) {
	values := ThemePaper.Values()
	for _, theme := range []Theme{ThemePaper, ThemeDesk, ThemeCabinet, ThemePlain} {
		if !slices.Contains(values, string(theme)) {
			t.Errorf("Values() = %v, missing %q", values, theme)
		}
	}
}
