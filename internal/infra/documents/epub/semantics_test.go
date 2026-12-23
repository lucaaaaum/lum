package epub

import (
	"strings"
	"testing"
)

// What a book does for accessibility reaches the reader: the rewrite removes
// only what it lists, and these tests hold that, so a later rule cannot strip
// a book's semantics silently.
func TestUnitKeepsTheBooksSemantics(t *testing.T) {
	r := dom(t, map[string]string{
		"OEBPS/text/chapter 1.xhtml": `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="pt-BR" xml:lang="pt-BR" dir="ltr">
<head><title>I. Do título</title></head>
<body>
<section epub:type="chapter" role="doc-chapter" aria-labelledby="t1">
<h1 id="t1">I. Do título</h1>
<h2>Uma noite</h2>
<p lang="la" dir="ltr">Arma virumque cano.</p>
<p dir="rtl" lang="he">שלום</p>
<img src="../images/capitu.png" alt="Capitu, de olhos de ressaca"/>
<img src="../images/capitu.png" alt="" role="presentation"/>
<figure aria-describedby="cap"><img src="../images/capitu.png" alt="Capitu"/><figcaption id="cap">Capitu</figcaption></figure>
<ul><li>um</li></ul>
<ol start="3"><li>três</li></ol>
<dl><dt>ressaca</dt><dd>maré</dd></dl>
<table><caption>Capítulos</caption><thead><tr><th scope="col" abbr="Cap.">Capítulo</th></tr></thead><tbody><tr><td headers="h1">I</td></tr></tbody></table>
<math xmlns="http://www.w3.org/1998/Math/MathML" alttext="x ao quadrado"><msup><mi>x</mi><mn>2</mn></msup></math>
<a epub:type="noteref" role="doc-noteref" href="#n1" aria-label="Nota 1">1</a>
<aside epub:type="footnote" role="doc-footnote" id="n1"><p>O Engenho Novo.</p></aside>
<span epub:type="pagebreak" role="doc-pagebreak" id="p12" aria-label="12"/>
<p aria-hidden="true">decorativo</p>
<abbr title="Dom">D.</abbr>
</section>
</body>
</html>`,
	})
	got, err := NewFormat().Unit(t.Context(), r, r.Size(), "c1")
	if err != nil {
		t.Fatalf("Unit: %v", err)
	}
	text := string(got.Body)
	for _, kept := range []string{
		`lang="pt-BR"`,
		`xml:lang="pt-BR"`,
		`dir="ltr"`,
		`<p dir="rtl" lang="he">`,
		`<p lang="la" dir="ltr">`,
		`epub:type="chapter"`,
		`role="doc-chapter"`,
		`aria-labelledby="t1"`,
		`<h1 id="t1">`,
		`<h2>`,
		`alt="Capitu, de olhos de ressaca"`,
		`alt="" role="presentation"`,
		`aria-describedby="cap"`,
		`<figcaption id="cap">`,
		`<ul><li>`,
		`<ol start="3">`,
		`<dl><dt>`,
		`<caption>Capítulos</caption>`,
		`<th scope="col" abbr="Cap.">`,
		`<td headers="h1">`,
		`<math xmlns="http://www.w3.org/1998/Math/MathML" alttext="x ao quadrado">`,
		`<msup><mi>x</mi><mn>2</mn></msup>`,
		`role="doc-noteref"`,
		`aria-label="Nota 1"`,
		`epub:type="footnote"`,
		`role="doc-pagebreak"`,
		`aria-label="12"`,
		`aria-hidden="true"`,
		`<abbr title="Dom">`,
	} {
		if !strings.Contains(text, kept) {
			t.Errorf("the rewritten unit lost %s:\n%s", kept, text)
		}
	}
}
