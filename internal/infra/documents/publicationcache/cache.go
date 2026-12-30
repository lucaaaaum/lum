// Package publicationcache keeps the publications read last, since describing
// one takes reading its whole file.
package publicationcache

import (
	"container/list"
	"sync"

	"lum/internal/domain/documents"
)

// Cache holds publications up to a number of parts (units, headings and
// resources) rather than of books, because one PDF may have as many pages as
// a hundred novels have chapters. The publications it returns are shared, so
// nobody may change them.
type Cache struct {
	mu       sync.Mutex
	maxParts int
	parts    int
	// recent goes from the publication used last to the one used longest ago.
	recent   *list.List
	byDigest map[string]*list.Element
}

type entry struct {
	digest      string
	publication *documents.Publication
	parts       int
}

func New(maxParts int) *Cache {
	return &Cache{maxParts: maxParts, recent: list.New(), byDigest: map[string]*list.Element{}}
}

// Get returns the publication of the file with this SHA-256, which names its
// content and so never goes stale, calling read when the cache lacks it. A
// failed read is not kept.
func (c *Cache) Get(digest string, read func() (*documents.Publication, error)) (*documents.Publication, error) {
	if publication := c.find(digest); publication != nil {
		return publication, nil
	}
	publication, err := read()
	if err != nil {
		return nil, err
	}
	c.keep(digest, publication)
	return publication, nil
}

func (c *Cache) find(digest string) *documents.Publication {
	c.mu.Lock()
	defer c.mu.Unlock()
	element := c.byDigest[digest]
	if element == nil {
		return nil
	}
	c.recent.MoveToFront(element)
	return element.Value.(*entry).publication
}

func (c *Cache) keep(digest string, publication *documents.Publication) {
	parts := partsOf(publication)
	c.mu.Lock()
	defer c.mu.Unlock()
	if parts > c.maxParts || c.byDigest[digest] != nil {
		return
	}
	c.byDigest[digest] = c.recent.PushFront(&entry{digest: digest, publication: publication, parts: parts})
	c.parts += parts
	for c.parts > c.maxParts {
		oldest := c.recent.Remove(c.recent.Back()).(*entry)
		delete(c.byDigest, oldest.digest)
		c.parts -= oldest.parts
	}
}

func partsOf(p *documents.Publication) int {
	parts := 1 + len(p.Resources) + headingsIn(p.TableOfContents)
	for _, unit := range p.ReadingOrder {
		parts += 1 + len(unit.Resources)
	}
	return parts
}

func headingsIn(headings []documents.Heading) int {
	count := len(headings)
	for _, heading := range headings {
		count += headingsIn(heading.Children)
	}
	return count
}
