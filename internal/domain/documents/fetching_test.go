package documents

import "testing"

func pages(n int) *int { return &n }

func TestReaderFetchWithin(t *testing.T) {
	limit := ReaderFetch{Ahead: 10, Behind: 5}
	tests := []struct {
		name          string
		ahead, behind *int
		want          ReaderFetch
	}{
		{"no choice takes the limit", nil, nil, ReaderFetch{Ahead: 10, Behind: 5}},
		{"less than the limit is kept", pages(3), pages(0), ReaderFetch{Ahead: 3, Behind: 0}},
		{"a choice saved under a higher limit is capped", pages(40), pages(8), ReaderFetch{Ahead: 10, Behind: 5}},
		{"each direction on its own", pages(2), nil, ReaderFetch{Ahead: 2, Behind: 5}},
	}
	for _, test := range tests {
		if got := limit.Within(test.ahead, test.behind); got != test.want {
			t.Errorf("%s: Within() = %+v, want %+v", test.name, got, test.want)
		}
	}
}

func TestReaderFetchAllows(t *testing.T) {
	limit := ReaderFetch{Ahead: 10, Behind: 5}
	tests := []struct {
		name          string
		ahead, behind *int
		want          bool
	}{
		{"no change", nil, nil, true},
		{"the limit itself", pages(10), pages(5), true},
		{"less", pages(0), nil, true},
		{"more ahead", pages(11), nil, false},
		{"more behind", nil, pages(6), false},
	}
	for _, test := range tests {
		if got := limit.Allows(test.ahead, test.behind); got != test.want {
			t.Errorf("%s: Allows() = %v, want %v", test.name, got, test.want)
		}
	}
}

func TestIsValidReaderFetchPages(t *testing.T) {
	tests := map[int]bool{-1: false, 0: true, 10: true, 100_000: true}
	for pages, want := range tests {
		if got := IsValidReaderFetchPages(pages); got != want {
			t.Errorf("IsValidReaderFetchPages(%d) = %v, want %v", pages, got, want)
		}
	}
}
