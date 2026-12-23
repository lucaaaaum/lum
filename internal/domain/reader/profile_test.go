package reader

import (
	"slices"
	"testing"
)

func TestTheSystemDefaultTurnsPages(t *testing.T) {
	if got := SystemDefault().Flow; got != FlowPaged {
		t.Errorf("SystemDefault().Flow = %q, want paged", got)
	}
	if !slices.Contains(Flow("").Values(), string(SystemDefault().Flow)) {
		t.Errorf("the default flow is not one of %v", Flow("").Values())
	}
}

func TestTheSystemDefaultShowsEveryPopup(t *testing.T) {
	if got := SystemDefault(); !got.NotePopups || !got.LinkPopups || !got.ExternalLinkPopups {
		t.Errorf("SystemDefault() = %+v, want every popup on", got)
	}
}

func TestTheSystemDefaultWheelTurnsForward(t *testing.T) {
	if got := SystemDefault().WheelPaging; got != WheelPagingForward {
		t.Errorf("SystemDefault().WheelPaging = %q, want forward", got)
	}
}

func TestTheSystemDefaultOpensTheBookInTwoColumns(t *testing.T) {
	if got := SystemDefault().ColumnCount; got != 2 {
		t.Errorf("SystemDefault().ColumnCount = %d, want 2", got)
	}
}

func TestTheSystemDefaultIsOneOfTheChoices(t *testing.T) {
	defaults := SystemDefault()
	for _, choice := range []struct {
		value  string
		values []string
	}{
		{string(defaults.Typeface), Typeface("").Values()},
		{string(defaults.TextAlign), TextAlign("").Values()},
		{string(defaults.Palette), Palette("").Values()},
	} {
		if !slices.Contains(choice.values, choice.value) {
			t.Errorf("default %q is not one of %v", choice.value, choice.values)
		}
	}
}
