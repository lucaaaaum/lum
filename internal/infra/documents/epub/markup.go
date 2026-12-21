package epub

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	xhtmlNS = "http://www.w3.org/1999/xhtml"
	svgNS   = "http://www.w3.org/2000/svg"
	xlinkNS = "http://www.w3.org/1999/xlink"
	xmlNS   = "http://www.w3.org/XML/1998/namespace"
	epubNS  = "http://www.idpf.org/2007/ops"
)

// The reader swaps these attributes for the resources and units they name,
// which it fetches itself: the browser never loads anything from the book by
// URL.
const (
	resourceAttributePrefix = "data-lum-"
	unitAttribute           = "data-lum-unit"
	fragmentAttribute       = "data-lum-fragment"
)

var knownPrefixes = map[string]string{
	xlinkNS: "xlink",
	epubNS:  "epub",
}

type markup struct {
	text       []byte
	characters int
	resources  []string
}

// rewriteMarkup makes an XHTML or SVG document of the book safe to show
// inside lum's own pages and ready for the reader:
//
//   - scripts, event handlers, javascript: links and elements that load
//     other pages (base, iframe, embed, meta http-equiv…) are removed, so a
//     book can never run code with the reader's session;
//   - references to the book's files become data-lum-* attributes naming the
//     resource or unit, and references outside the book are dropped, so
//     opening a book reveals nothing to a third party;
//   - images get their size, so the page keeps its layout while they load;
//   - styles are rewritten as rewriteStyle describes.
//
// The output is XML, written with each element's namespace declared on it,
// and it counts the characters of the text the reader will see.
func (b *book) rewriteMarkup(base string, raw []byte) (*markup, error) {
	r := &rewriter{book: b, base: base}
	r.out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	d := newDecoder(raw)
	for {
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, unreadable(err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			r.start(t)
		case xml.EndElement:
			r.end()
		case xml.CharData:
			r.text(t)
		}
	}
	if len(r.stack) > 0 {
		return nil, unreadable(errors.New("the document ends inside an element"))
	}
	return &markup{text: r.out.Bytes(), characters: r.characters, resources: r.refs.ids}, nil
}

type rewriter struct {
	*book
	base       string
	out        bytes.Buffer
	refs       idSet
	stack      []frame
	tagOpen    bool
	styleText  strings.Builder
	characters int
	afterSpace bool
}

type frame struct {
	skip      bool
	name      string
	namespace string
	counted   bool
	style     bool
}

func (r *rewriter) start(t xml.StartElement) {
	parent := frame{}
	if len(r.stack) > 0 {
		parent = r.stack[len(r.stack)-1]
	}
	namespace, name := t.Name.Space, t.Name.Local
	if namespace == "" {
		namespace = xhtmlNS
	}
	if parent.skip || removed(namespace, name, t.Attr) {
		r.stack = append(r.stack, frame{skip: true})
		return
	}
	attributes, keep := r.attributes(namespace, name, t.Attr)
	if !keep {
		r.stack = append(r.stack, frame{skip: true})
		return
	}
	r.closeTag()
	r.out.WriteString("<" + name)
	if namespace != parent.namespace {
		writeAttribute(&r.out, "xmlns", namespace)
	}
	prefixes := map[string]string{}
	for _, a := range attributes {
		writeAttribute(&r.out, qualifiedName(&r.out, prefixes, a), a.value)
	}
	r.tagOpen = true
	r.stack = append(r.stack, frame{
		name:      name,
		namespace: namespace,
		counted:   parent.counted || namespace == xhtmlNS && name == "body" || len(r.stack) == 0 && namespace == svgNS,
		style:     name == "style" && (namespace == xhtmlNS || namespace == svgNS),
	})
	if r.stack[len(r.stack)-1].style {
		r.styleText.Reset()
	}
}

var removedElements = map[string]bool{
	"base": true, "iframe": true, "frame": true, "frameset": true, "embed": true,
	"applet": true, "noscript": true, "portal": true,
}

var animationElements = map[string]bool{
	"animate": true, "set": true, "animateMotion": true, "animateColor": true, "animateTransform": true,
}

func removed(namespace, name string, attributes []xml.Attr) bool {
	switch {
	case name == "script":
		return true
	case namespace == xhtmlNS && removedElements[name]:
		return true
	case namespace == xhtmlNS && name == "meta":
		return attributeValue(attributes, "http-equiv") != ""
	// SVG animations can set an href to javascript: once the page is shown,
	// past any check of the attributes as written.
	case namespace == svgNS && animationElements[name]:
		return true
	}
	return false
}

func attributeValue(attributes []xml.Attr, name string) string {
	for _, a := range attributes {
		if a.Name.Space == "" && strings.EqualFold(a.Name.Local, name) {
			return a.Value
		}
	}
	return ""
}

type attribute struct {
	name      string
	namespace string
	value     string
}

var droppedAttributes = map[string]bool{
	"action": true, "formaction": true, "background": true, "longdesc": true,
	"ping": true, "lowsrc": true, "dynsrc": true, "manifest": true, "srcdoc": true,
}

// attributes rewrites an element's attributes, and tells whether the element
// stays: a stylesheet link that names nothing in the book goes away whole.
func (r *rewriter) attributes(namespace, name string, input []xml.Attr) ([]attribute, bool) {
	var output []attribute
	var image string
	for _, a := range input {
		space, local := a.Name.Space, a.Name.Local
		switch {
		case space == "xmlns" || space == "" && local == "xmlns":
		case strings.HasPrefix(strings.ToLower(local), "on"):
		case space == xmlNS && local == "base":
		case space == "" && droppedAttributes[strings.ToLower(local)]:
		case space == "" && local == "style":
			output = append(output, attribute{name: "style", value: r.rewriteDeclarations(r.base, a.Value, &r.refs)})
		case local == "href" && (space == "" || space == xlinkNS):
			output = append(output, r.href(namespace, name, a.Value)...)
		case space == "" && (local == "src" || local == "poster" || local == "data" && name == "object"):
			rewritten, id := r.resourceAttribute(local, a.Value)
			output = append(output, rewritten...)
			if local == "src" {
				image = id
			}
		case space == "" && local == "srcset":
			output = append(output, r.sourceSet(a.Value)...)
		case space == "":
			output = append(output, attribute{name: local, value: a.Value})
		default:
			output = append(output, attribute{name: local, namespace: space, value: a.Value})
		}
	}
	if namespace == xhtmlNS && name == "link" {
		return r.styleSheetLink(input, output)
	}
	if namespace == svgNS && name == "image" {
		image = imageOf(output)
	}
	if image != "" && (namespace == xhtmlNS && name == "img" || namespace == svgNS && name == "image") {
		output = r.withSize(output, image)
	}
	return output, true
}

// qualifiedName names an attribute as written, declaring its namespace's
// prefix on the element the first time the element uses it. Namespaces
// without a usual prefix get one of their own.
func qualifiedName(out *bytes.Buffer, prefixes map[string]string, a attribute) string {
	switch a.namespace {
	case "":
		return a.name
	case xmlNS:
		return "xml:" + a.name
	}
	prefix, declared := prefixes[a.namespace]
	if !declared {
		prefix = knownPrefixes[a.namespace]
		if prefix == "" {
			prefix = "ns" + strconv.Itoa(len(prefixes)+1)
		}
		prefixes[a.namespace] = prefix
		writeAttribute(out, "xmlns:"+prefix, a.namespace)
	}
	return prefix + ":" + a.name
}

// href handles links between documents, which become the unit they lead to,
// and, on SVG elements other than a, references to images.
func (r *rewriter) href(namespace, name, value string) []attribute {
	if namespace == svgNS && name != "a" {
		if strings.HasPrefix(strings.TrimSpace(value), "#") {
			return []attribute{{name: "href", value: value}}
		}
		rewritten, _ := r.resourceAttribute("href", value)
		return rewritten
	}
	if namespace == xhtmlNS && name == "link" {
		rewritten, _ := r.resourceAttribute("href", value)
		return rewritten
	}
	target, ok := resolve(r.base, value)
	switch {
	case !ok:
		return nil
	case target.external:
		if externalLink(target.raw) {
			return []attribute{{name: "href", value: target.raw}}
		}
		return nil
	case target.path == r.base:
		return []attribute{{name: "href", value: "#" + target.fragment}}
	}
	it := r.byPath[target.path]
	if it == nil || !it.unit {
		return nil
	}
	link := []attribute{{name: "href", value: "#" + target.fragment}, {name: unitAttribute, value: it.id}}
	if target.fragment != "" {
		link = append(link, attribute{name: fragmentAttribute, value: target.fragment})
	}
	return link
}

func externalLink(raw string) bool {
	scheme, _, _ := strings.Cut(raw, ":")
	switch strings.ToLower(scheme) {
	case "http", "https", "mailto", "tel":
		return true
	}
	return false
}

// resourceAttribute renames an attribute that loads a file of the book to
// data-lum-<name>, holding the resource's identifier. Inline images (data:
// URLs) stay as they are, and anything else, such as a file on another
// server, is dropped.
func (r *rewriter) resourceAttribute(name, value string) ([]attribute, string) {
	trimmed := strings.TrimSpace(value)
	if hasPrefixFold(trimmed, "data:image/") {
		return []attribute{{name: name, value: value}}, ""
	}
	it := r.resourceAt(r.base, trimmed)
	if it == nil || unsafeMediaType(it.mediaType) {
		return nil, ""
	}
	r.refs.add(it.id)
	return []attribute{{name: resourceAttributePrefix + name, value: it.id}}, it.id
}

func (r *rewriter) sourceSet(value string) []attribute {
	var candidates []string
	for candidate := range strings.SplitSeq(value, ",") {
		fields := strings.Fields(candidate)
		if len(fields) == 0 {
			continue
		}
		it := r.resourceAt(r.base, fields[0])
		if it == nil || unsafeMediaType(it.mediaType) {
			continue
		}
		r.refs.add(it.id)
		candidates = append(candidates, strings.Join(append([]string{it.id}, fields[1:]...), " "))
	}
	if len(candidates) == 0 {
		return nil
	}
	return []attribute{{name: resourceAttributePrefix + "srcset", value: strings.Join(candidates, ", ")}}
}

func (r *rewriter) styleSheetLink(input []xml.Attr, output []attribute) ([]attribute, bool) {
	if !slices.Contains(strings.Fields(strings.ToLower(attributeValue(input, "rel"))), "stylesheet") {
		return nil, false
	}
	id := valueOf(output, resourceAttributePrefix+"href")
	it := r.items[id]
	if it == nil {
		return nil, false
	}
	if sheet, err := r.styleSheetOf(it); err == nil {
		r.refs.add(sheet.resources...)
	}
	link := []attribute{{name: "rel", value: "stylesheet"}, {name: resourceAttributePrefix + "href", value: id}}
	if media := valueOf(output, "media"); media != "" {
		link = append(link, attribute{name: "media", value: media})
	}
	return link, true
}

func valueOf(attributes []attribute, name string) string {
	for _, a := range attributes {
		if a.name == name {
			return a.value
		}
	}
	return ""
}

func imageOf(attributes []attribute) string {
	return valueOf(attributes, resourceAttributePrefix+"href")
}

// withSize gives an image the size of its file when the document sets
// neither width nor height, so its place is reserved before it loads.
func (r *rewriter) withSize(attributes []attribute, id string) []attribute {
	if valueOf(attributes, "width") != "" || valueOf(attributes, "height") != "" {
		return attributes
	}
	it := r.items[id]
	if it == nil {
		return attributes
	}
	width, height := r.size(it)
	if width == 0 || height == 0 {
		return attributes
	}
	return append(attributes,
		attribute{name: "width", value: strconv.Itoa(width)},
		attribute{name: "height", value: strconv.Itoa(height)},
	)
}

func (r *rewriter) closeTag() {
	if r.tagOpen {
		r.out.WriteByte('>')
		r.tagOpen = false
	}
}

func (r *rewriter) end() {
	f := r.stack[len(r.stack)-1]
	r.stack = r.stack[:len(r.stack)-1]
	if f.skip {
		return
	}
	if f.style && r.styleText.Len() > 0 {
		r.closeTag()
		writeText(&r.out, r.rewriteStyle(r.base, r.styleText.String(), &r.refs))
	}
	if r.tagOpen {
		r.out.WriteString("/>")
		r.tagOpen = false
		return
	}
	r.out.WriteString("</" + f.name + ">")
}

func (r *rewriter) text(t xml.CharData) {
	if len(r.stack) == 0 {
		return
	}
	f := r.stack[len(r.stack)-1]
	switch {
	case f.skip:
	case f.style:
		r.styleText.Write(t)
	default:
		r.closeTag()
		writeText(&r.out, string(t))
		if f.counted {
			r.count(string(t))
		}
	}
}

// count adds the characters a reader sees, taking each run of white space as
// the single space a browser shows.
func (r *rewriter) count(text string) {
	for _, c := range text {
		if unicode.IsSpace(c) {
			if !r.afterSpace {
				r.characters++
				r.afterSpace = true
			}
			continue
		}
		r.characters++
		r.afterSpace = false
	}
}

func writeAttribute(out *bytes.Buffer, name, value string) {
	out.WriteString(" " + name + `="`)
	attributeEscaper.WriteString(out, value)
	out.WriteByte('"')
}

func writeText(out *bytes.Buffer, text string) {
	textEscaper.WriteString(out, text)
}

var (
	attributeEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;", "\n", "&#xA;", "\r", "&#xD;", "\t", "&#x9;")
	textEscaper      = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)
