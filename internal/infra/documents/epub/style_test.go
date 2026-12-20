package epub

import (
	"testing"
)

func styleBook(t *testing.T) *book {
	t.Helper()
	r := dom(t, map[string]string{
		"OEBPS/styles/base.css":   `@charset "utf-8"; @namespace epub "http://www.idpf.org/2007/ops"; p { margin: 0 }`,
		"OEBPS/styles/print.css":  `@import "book.css"; h1 { page-break-before: always }`,
		"OEBPS/styles/nested.css": `@import url(nested.css); em { font-style: italic }`,
	})
	b, err := open(r, r.Size())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"base", "print", "nested"} {
		it := &item{id: name, path: "OEBPS/styles/" + name + ".css", mediaType: "text/css"}
		b.items[it.id], b.byPath[it.path] = it, it
	}
	return b
}

func TestRewriteStyle(t *testing.T) {
	tests := []struct {
		name      string
		css       string
		want      string
		resources []string
	}{
		{
			"urls",
			`a { background: url( ../images/capitu.png ) } b { background: URL('../images/capitu.png') } c { background: url("../images/missing.png") } d { mask: url(#shape) } e { background: url(data:image/png;base64,AAA=) } f { background: url() } g { background: myurl(x) }`,
			`a { background: url("lum:portrait") } b { background: url("lum:portrait") } c { background: url("about:invalid") } d { mask: url(#shape) } e { background: url(data:image/png;base64,AAA=) } f { background: url() } g { background: myurl(x) }`,
			[]string{"portrait"},
		},
		{
			"escapes and strings",
			`a::before { content: "url(../images/capitu.png) !important" } b { background: url(../images/capit\u.png) } c { content: '\'' } d { content: "\"" }`,
			`a::before { content: "url(../images/capitu.png) !important" } b { background: url("lum:portrait") } c { content: '\'' } d { content: "\"" }`,
			[]string{"portrait"},
		},
		{
			"important and comments",
			`a { color: red !important; margin: 0 ! /* why */ IMPORTANT } b { content: "!" } c { color: blue !importantly } /* unterminated`,
			`a { color: red ; margin: 0  } b { content: "!" } c { color: blue !importantly } `,
			nil,
		},
		{
			"statements",
			`@charset "utf-8"; @namespace svg url(http://www.w3.org/2000/svg); @import url("base.css") screen and (min-width: 30em); @import 'base.css'; @import "missing.css"; @import ; @media print { @import "base.css"; } @font-face { src: url(../fonts/serif.otf) }`,
			`  @media screen and (min-width: 30em) {
  p { margin: 0 }
}
    @media print { @import "base.css"; } @font-face { src: url("lum:font") }`,
			[]string{"font"},
		},
		{
			"import cycles",
			`@import "nested.css"; @import "print.css" layer(old);`,
			" em { font-style: italic }  h1 { page-break-before: always }",
			nil,
		},
	}
	for _, tt := range tests {
		b := styleBook(t)
		var refs idSet
		_, got := b.rewriteRules("OEBPS/styles/book.css", tt.css, &refs, map[string]bool{"OEBPS/styles/book.css": true}, 0)
		if got != tt.want {
			t.Errorf("%s: rewriteRules =\n%q\nwant\n%q", tt.name, got, tt.want)
		}
		if len(refs.ids) != len(tt.resources) || len(refs.ids) > 0 && refs.ids[0] != tt.resources[0] {
			t.Errorf("%s: resources = %v, want %v", tt.name, refs.ids, tt.resources)
		}
	}
}

func TestRewriteStyleKeepsNamespacesAheadOfTheLayer(t *testing.T) {
	b := styleBook(t)
	var refs idSet
	got := b.rewriteStyle("OEBPS/styles/book.css", `@import "base.css"; @namespace m "http://www.w3.org/1998/Math/MathML"; m|math { display: block }`, &refs)
	want := `@namespace epub "http://www.idpf.org/2007/ops";
@namespace m "http://www.w3.org/1998/Math/MathML";
@layer publisher {
  p { margin: 0 }  m|math { display: block }
}
`
	if got != want {
		t.Errorf("rewriteStyle =\n%s\nwant\n%s", got, want)
	}
}

func TestRewriteDeclarations(t *testing.T) {
	b := styleBook(t)
	var refs idSet
	got := b.rewriteDeclarations("OEBPS/text/chapter 1.xhtml", `background: url(../images/capitu.png) !important; @import "x.css"`, &refs)
	if want := `background: url("lum:portrait") ; `; got != want {
		t.Errorf("rewriteDeclarations = %q, want %q", got, want)
	}
}

func TestResolve(t *testing.T) {
	tests := []struct {
		base, ref string
		want      reference
		ok        bool
	}{
		{"OEBPS/text/c1.xhtml", "../images/a%20b.png", reference{path: "OEBPS/images/a b.png"}, true},
		{"OEBPS/text/c1.xhtml", "c2.xhtml#x", reference{path: "OEBPS/text/c2.xhtml", fragment: "x"}, true},
		{"OEBPS/text/c1.xhtml", "#x", reference{path: "OEBPS/text/c1.xhtml", fragment: "x"}, true},
		{"OEBPS/text/c1.xhtml", "/OEBPS/c2.xhtml", reference{path: "OEBPS/c2.xhtml"}, true},
		{"OEBPS/text/c1.xhtml", "100%.xhtml#y", reference{path: "OEBPS/text/100%.xhtml", fragment: "y"}, true},
		{"OEBPS/text/c1.xhtml", "../../../etc/passwd", reference{}, false},
		{"OEBPS/text/c1.xhtml", "https://example.org/x", reference{external: true, raw: "https://example.org/x"}, true},
		{"OEBPS/text/c1.xhtml", "mailto:capitu@example.org", reference{external: true, raw: "mailto:capitu@example.org"}, true},
	}
	for _, tt := range tests {
		got, ok := resolve(tt.base, tt.ref)
		if got != tt.want || ok != tt.ok {
			t.Errorf("resolve(%q, %q) = %+v, %v; want %+v, %v", tt.base, tt.ref, got, ok, tt.want, tt.ok)
		}
	}
}

func TestImageSize(t *testing.T) {
	tests := []struct {
		name, mediaType, raw string
		width, height        int
	}{
		{"png", "image/png", pngOf(t, 12, 7), 12, 7},
		{"broken png", "image/png", "not a png", 0, 0},
		{"svg in pixels", "image/svg+xml", `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" width="120px" height="80.4"/>`, 120, 80},
		{"svg viewBox", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg" width="100%" viewBox="0,0 300 150"/>`, 300, 150},
		{"svg in other units", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg" width="3cm" height="2cm" viewBox="0 0 -1 2"/>`, 0, 0},
		{"svg without a size", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg"/>`, 0, 0},
		{"broken svg", "image/svg+xml", `<svg`, 0, 0},
	}
	for _, tt := range tests {
		width, height := imageSize(tt.mediaType, []byte(tt.raw))
		if width != tt.width || height != tt.height {
			t.Errorf("%s: imageSize = %d×%d, want %d×%d", tt.name, width, height, tt.width, tt.height)
		}
	}
}

func TestSizeIsReadOnce(t *testing.T) {
	b := styleBook(t)
	portrait := b.items["portrait"]
	if w, h := b.size(portrait); w != 40 || h != 30 {
		t.Fatalf("size = %d×%d", w, h)
	}
	delete(b.entries, portrait.path)
	if w, h := b.size(portrait); w != 40 || h != 30 {
		t.Errorf("size after the file is gone = %d×%d, want the size read before", w, h)
	}
	if w, h := b.size(b.items["style"]); w != 0 || h != 0 {
		t.Errorf("size of a stylesheet = %d×%d", w, h)
	}
}
