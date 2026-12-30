package publicationcache

import (
	"errors"
	"sync"
	"testing"

	"lum/internal/domain/documents"
)

func TestReadsEachFileOnce(t *testing.T) {
	cache, shelf := New(100), &shelf{t: t}
	first := shelf.get(cache, "dom-casmurro", 3)
	if again := shelf.get(cache, "dom-casmurro", 3); again != first {
		t.Error("the second reader got another publication")
	}
	shelf.wasRead("dom-casmurro", 1)
}

func TestForgetsTheOneUsedLongestAgo(t *testing.T) {
	cache, shelf := New(10), &shelf{t: t}
	shelf.get(cache, "helena", 4)
	shelf.get(cache, "iaia-garcia", 4)
	shelf.get(cache, "helena", 4)
	shelf.get(cache, "quincas-borba", 4)

	shelf.get(cache, "helena", 4)
	shelf.wasRead("helena", 1)
	shelf.get(cache, "iaia-garcia", 4)
	shelf.wasRead("iaia-garcia", 2)
}

func TestDoesNotKeepWhatIsLargerThanItself(t *testing.T) {
	cache, shelf := New(10), &shelf{t: t}
	shelf.get(cache, "helena", 4)
	shelf.get(cache, "encyclopedie", 50)
	shelf.get(cache, "encyclopedie", 50)
	shelf.wasRead("encyclopedie", 2)
	shelf.get(cache, "helena", 4)
	shelf.wasRead("helena", 1)
}

func TestDoesNotKeepAFailure(t *testing.T) {
	cache, shelf := New(10), &shelf{t: t}
	failure := errors.New("damaged")
	if _, err := cache.Get("helena", func() (*documents.Publication, error) { return nil, failure }); !errors.Is(err, failure) {
		t.Errorf("got %v, want the failure", err)
	}
	shelf.get(cache, "helena", 4)
	shelf.wasRead("helena", 1)
}

func TestCountsEveryPart(t *testing.T) {
	publication := &documents.Publication{
		ReadingOrder:    []documents.Unit{{Resources: []string{"style", "font"}}, {}},
		Resources:       []documents.Resource{{}, {}},
		TableOfContents: []documents.Heading{{Children: []documents.Heading{{}, {}}}},
	}
	if parts := partsOf(publication); parts != 10 {
		t.Errorf("got %d parts, want 10", parts)
	}
}

func TestServesReadersAtOnce(t *testing.T) {
	cache := New(20)
	var readers sync.WaitGroup
	for i := range 50 {
		readers.Go(func() {
			digest := string(rune('a' + i%8))
			if _, err := cache.Get(digest, func() (*documents.Publication, error) { return withUnits(3), nil }); err != nil {
				t.Error(err)
			}
		})
	}
	readers.Wait()
	if cache.parts > cache.maxParts || cache.recent.Len() != len(cache.byDigest) {
		t.Errorf("holds %d parts, %d in order and %d by digest", cache.parts, cache.recent.Len(), len(cache.byDigest))
	}
}

// shelf counts how many times each file was read.
type shelf struct {
	t    *testing.T
	read map[string]int
}

func (s *shelf) get(cache *Cache, digest string, parts int) *documents.Publication {
	s.t.Helper()
	publication, err := cache.Get(digest, func() (*documents.Publication, error) {
		if s.read == nil {
			s.read = map[string]int{}
		}
		s.read[digest]++
		return withUnits(parts - 1), nil
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return publication
}

func (s *shelf) wasRead(digest string, times int) {
	s.t.Helper()
	if s.read[digest] != times {
		s.t.Errorf("%s was read %d times, want %d", digest, s.read[digest], times)
	}
}

func withUnits(units int) *documents.Publication {
	return &documents.Publication{ReadingOrder: make([]documents.Unit, units)}
}
