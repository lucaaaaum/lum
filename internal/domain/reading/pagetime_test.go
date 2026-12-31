package reading

import "testing"

func TestCountedSeconds(t *testing.T) {
	tests := []struct {
		seconds int
		want    int
		counts  bool
	}{
		{0, 0, false},
		{MinPageSeconds - 1, 0, false},
		{MinPageSeconds, MinPageSeconds, true},
		{60, 60, true},
		{MaxPageSeconds, MaxPageSeconds, true},
		{MaxPageSeconds * 10, MaxPageSeconds, true},
	}
	for _, test := range tests {
		got, counts := CountedSeconds(test.seconds)
		if got != test.want || counts != test.counts {
			t.Errorf("CountedSeconds(%d) = %d, %v, want %d, %v", test.seconds, got, counts, test.want, test.counts)
		}
	}
}
