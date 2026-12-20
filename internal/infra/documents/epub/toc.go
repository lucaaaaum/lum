package epub

import (
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strings"

	"lum/internal/domain/documents"
)

// tableOfContents reads the EPUB 3 navigation document, and the EPUB 2 NCX
// when there is none or it lists nothing, since many files carry both and
// some only the older one. A book with neither has an empty table.
func (b *book) tableOfContents() []documents.Heading {
	for _, it := range b.items {
		if slices.Contains(it.properties, "nav") {
			if headings := b.navHeadings(it); len(headings) > 0 {
				return headings
			}
		}
	}
	if ncx := b.ncx(); ncx != nil {
		return b.ncxHeadings(ncx)
	}
	return nil
}

func (b *book) ncx() *item {
	if it := b.items[b.ncxId]; it != nil {
		return it
	}
	for _, it := range b.items {
		if it.mediaType == "application/x-dtbncx+xml" {
			return it
		}
	}
	return nil
}

func (b *book) navHeadings(nav *item) []documents.Heading {
	root, err := b.tree(nav)
	if err != nil {
		return nil
	}
	isNav := func(n *node) bool { return n.local == "nav" }
	toc := root.find(func(n *node) bool {
		return isNav(n) && slices.Contains(strings.Fields(n.attribute("type")), "toc")
	})
	if toc == nil {
		toc = root.find(isNav)
	}
	if toc == nil {
		return nil
	}
	list := toc.find(func(n *node) bool { return n.local == "ol" })
	if list == nil {
		return nil
	}
	return b.listHeadings(nav.path, list)
}

func (b *book) listHeadings(base string, list *node) []documents.Heading {
	var headings []documents.Heading
	for _, entry := range list.elements("li") {
		heading := documents.Heading{}
		for _, child := range entry.children {
			switch child.local {
			case "a", "span":
				if heading.Title == "" {
					heading.Title = collapseSpaces(child.textContent())
					heading.UnitId, heading.Fragment = b.target(base, child.attribute("href"))
				}
			case "ol":
				heading.Children = b.listHeadings(base, child)
			}
		}
		if heading.Title != "" || len(heading.Children) > 0 {
			headings = append(headings, heading)
		}
	}
	return headings
}

func (b *book) ncxHeadings(ncx *item) []documents.Heading {
	root, err := b.tree(ncx)
	if err != nil {
		return nil
	}
	navMap := root.find(func(n *node) bool { return n.local == "navMap" })
	if navMap == nil {
		return nil
	}
	return b.navPointHeadings(ncx.path, navMap)
}

func (b *book) navPointHeadings(base string, parent *node) []documents.Heading {
	var headings []documents.Heading
	for _, point := range parent.elements("navPoint") {
		heading := documents.Heading{Children: b.navPointHeadings(base, point)}
		if label := point.find(func(n *node) bool { return n.local == "navLabel" }); label != nil {
			heading.Title = collapseSpaces(label.textContent())
		}
		if content := point.find(func(n *node) bool { return n.local == "content" }); content != nil {
			heading.UnitId, heading.Fragment = b.target(base, content.attribute("src"))
		}
		if heading.Title != "" || len(heading.Children) > 0 {
			headings = append(headings, heading)
		}
	}
	return headings
}

// target finds the unit a table of contents entry leads to. An entry that
// leads outside the reading order points nowhere.
func (b *book) target(base, href string) (string, string) {
	if href == "" {
		return "", ""
	}
	ref, ok := resolve(base, href)
	if !ok || ref.external {
		return "", ""
	}
	it := b.byPath[ref.path]
	if it == nil || !it.unit {
		return "", ""
	}
	return it.id, ref.fragment
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// node is an element of a small XML tree, enough to walk a navigation
// document; text nodes have no name.
type node struct {
	local      string
	attributes []xml.Attr
	children   []*node
	text       string
}

func (b *book) tree(it *item) (*node, error) {
	raw, err := b.read(it)
	if err != nil {
		return nil, err
	}
	d := newDecoder(raw)
	root := &node{}
	stack := []*node{root}
	for {
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			return root, nil
		}
		if err != nil {
			return nil, err
		}
		parent := stack[len(stack)-1]
		switch t := token.(type) {
		case xml.StartElement:
			child := &node{local: t.Name.Local, attributes: t.Attr}
			parent.children = append(parent.children, child)
			stack = append(stack, child)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			parent.children = append(parent.children, &node{text: string(t)})
		}
	}
}

func (n *node) find(match func(*node) bool) *node {
	for _, child := range n.children {
		if match(child) {
			return child
		}
		if found := child.find(match); found != nil {
			return found
		}
	}
	return nil
}

func (n *node) elements(local string) []*node {
	var elements []*node
	for _, child := range n.children {
		if child.local == local {
			elements = append(elements, child)
		}
	}
	return elements
}

// attribute reads an attribute by its local name, whatever its namespace, so
// epub:type is "type".
func (n *node) attribute(local string) string {
	for _, a := range n.attributes {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func (n *node) textContent() string {
	if n.local == "" {
		return n.text
	}
	var b strings.Builder
	for _, child := range n.children {
		b.WriteString(child.textContent())
	}
	return b.String()
}
