package display

import (
	"slices"
	"testing"
)

func TestBookViewValues(t *testing.T) {
	values := BookViewFront.Values()
	for _, view := range []BookView{BookViewFront, BookViewAbove, BookViewAboveTurned, BookViewSide, BookViewSidePerspective} {
		if !slices.Contains(values, string(view)) {
			t.Errorf("Values() = %v, missing %q", values, view)
		}
	}
}
