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
