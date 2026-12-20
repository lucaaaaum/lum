package documents

import "testing"

func TestReaderFetchWithin(t *testing.T) {
	pages := func(n int) *int { return &n }
	limit := ReaderFetch{Ahead: 10, Behind: 5}
	tests := []struct {
		name          string
		ahead, behind *int
		want          ReaderFetch
	}{
		{"no choice takes the limit", nil, nil, ReaderFetch{Ahead: 10, Behind: 5}},
		{"less than the limit is kept", pages(3), pages(0), ReaderFetch{Ahead: 3, Behind: 0}},
		{"more than the limit is capped", pages(40), pages(8), ReaderFetch{Ahead: 10, Behind: 5}},
		{"each direction on its own", pages(2), nil, ReaderFetch{Ahead: 2, Behind: 5}},
	}
	for _, test := range tests {
		if got := limit.Within(test.ahead, test.behind); got != test.want {
			t.Errorf("%s: Within() = %+v, want %+v", test.name, got, test.want)
		}
	}
}

func TestIsValidReaderFetchPages(t *testing.T) {
	tests := map[int]bool{-1: false, 0: true, 10: true, MaxReaderFetchPages: true, MaxReaderFetchPages + 1: false}
	for pages, want := range tests {
		if got := IsValidReaderFetchPages(pages); got != want {
			t.Errorf("IsValidReaderFetchPages(%d) = %v, want %v", pages, got, want)
		}
	}
}
