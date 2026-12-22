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
