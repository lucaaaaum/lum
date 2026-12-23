package display

import (
	"slices"
	"testing"
)

func TestMotionValues(t *testing.T) {
	values := MotionSystem.Values()
	for _, motion := range []Motion{MotionSystem, MotionReduce, MotionFull} {
		if !slices.Contains(values, string(motion)) {
			t.Errorf("Values() = %v, missing %q", values, motion)
		}
	}
}
