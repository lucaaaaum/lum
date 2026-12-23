package display

import (
	"slices"
	"testing"
)

func TestColorSchemeValues(t *testing.T) {
	values := ColorSchemeSystem.Values()
	for _, scheme := range []ColorScheme{ColorSchemeSystem, ColorSchemeLight, ColorSchemeDark} {
		if !slices.Contains(values, string(scheme)) {
			t.Errorf("Values() = %v, missing %q", values, scheme)
		}
	}
}
