package metadata

import (
	"archive/zip"
	"bytes"
	"reflect"
	"testing"

	"lum/internal/domain/documents"
)

const testContainer = `<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>`

func buildEPUB(t *testing.T, files map[string]string) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatalf("Create %s: %v", name, err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatalf("Write %s: %v", name, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return bytes.NewReader(buf.Bytes())
}

func extract(t *testing.T, opf string) *documents.Metadata {
	t.Helper()
	r := buildEPUB(t, map[string]string{
		"META-INF/container.xml": testContainer,
		"OEBPS/content.opf":      opf,
	})
	md, err := EPubMetadataExtractor{}.Extract(t.Context(), r, r.Size())
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	return md
}

func TestExtractEPUB3(t *testing.T) {
	md := extract(t, `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="pub-id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="pub-id">urn:uuid:0190f2a4-6b1c-7d3e-8f00-000000000001</dc:identifier>
    <dc:identifier id="isbn">9780000000002</dc:identifier>
    <meta refines="#isbn" property="identifier-type" scheme="onix:codelist5">15</meta>
    <dc:title id="t1">Dom
      Casmurro</dc:title>
    <dc:title id="t2">Romance</dc:title>
    <meta refines="#t2" property="title-type">subtitle</meta>
    <dc:creator id="c1">Machado de Assis</dc:creator>
    <meta refines="#c1" property="role" scheme="marc:relators">aut</meta>
    <meta refines="#c1" property="role" scheme="marc:relators">ill</meta>
    <meta refines="#c1" property="file-as">Assis, Machado de</meta>
    <dc:creator>Joaquim Nabuco</dc:creator>
    <dc:contributor id="c2">Ada Lovelace</dc:contributor>
    <meta refines="#c2" property="role" scheme="marc:relators">trl</meta>
    <dc:contributor id="c3">Charles Babbage</dc:contributor>
    <meta refines="#c3" property="role" scheme="onix:codelist17">B06</meta>
    <dc:language>pt-BR</dc:language>
    <dc:publisher>Garnier</dc:publisher>
    <dc:date>1899</dc:date>
    <dc:description>  A story about Capitu.  </dc:description>
    <meta property="dcterms:modified">2026-01-01T00:00:00Z</meta>
  </metadata>
</package>`)

	want := &documents.Metadata{
		Titles:   []string{"Dom Casmurro"},
		Subtitle: "Romance",
		Contributors: []documents.Contributor{
			{Name: "Machado de Assis", SortName: "Assis, Machado de", Roles: []documents.Role{{Value: "aut", Scheme: "marc:relators"}, {Value: "ill", Scheme: "marc:relators"}}, Creator: true},
			{Name: "Joaquim Nabuco", Creator: true},
			{Name: "Ada Lovelace", Roles: []documents.Role{{Value: "trl", Scheme: "marc:relators"}}},
			{Name: "Charles Babbage", Roles: []documents.Role{{Value: "B06", Scheme: "onix:codelist17"}}},
		},
		Languages: []string{"pt-BR"},
		Publisher: "Garnier",
		Date:      "1899",
		Identifiers: []documents.Identifier{
			{Scheme: "uuid", Value: "0190f2a4-6b1c-7d3e-8f00-000000000001"},
			{Scheme: "isbn", Value: "9780000000002"},
		},
		Description: "A story about Capitu.",
	}
	if !reflect.DeepEqual(md, want) {
		t.Errorf("got  %+v\nwant %+v", md, want)
	}
}

func TestExtractEPUB2(t *testing.T) {
	md := extract(t, `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="2.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf">
    <dc:identifier id="id" opf:scheme="ISBN">978-0-00-000000-2</dc:identifier>
    <dc:identifier opf:scheme="calibre">1234</dc:identifier>
    <dc:identifier>urn:isbn:9780000000002</dc:identifier>
    <dc:title>Dom Casmurro</dc:title>
    <dc:creator opf:role="aut" opf:file-as="Assis, Machado de">Machado de Assis</dc:creator>
    <dc:language>pt</dc:language>
    <dc:date opf:event="modification">2020-05-01</dc:date>
    <dc:date opf:event="publication">1899</dc:date>
  </metadata>
</package>`)

	want := &documents.Metadata{
		Titles: []string{"Dom Casmurro"},
		Contributors: []documents.Contributor{
			{Name: "Machado de Assis", SortName: "Assis, Machado de", Roles: []documents.Role{{Value: "aut"}}, Creator: true},
		},
		Languages: []string{"pt"},
		Date:      "1899",
		Identifiers: []documents.Identifier{
			{Scheme: "isbn", Value: "978-0-00-000000-2"},
			{Scheme: "calibre", Value: "1234"},
			{Scheme: "isbn", Value: "9780000000002"},
		},
	}
	if !reflect.DeepEqual(md, want) {
		t.Errorf("got  %+v\nwant %+v", md, want)
	}
}

func TestExtractRejectsArchiveWithoutContainer(t *testing.T) {
	r := buildEPUB(t, map[string]string{"OEBPS/content.opf": "<package/>"})
	if _, err := (EPubMetadataExtractor{}).Extract(t.Context(), r, r.Size()); err == nil {
		t.Fatal("got nil error, want one")
	}
}

func TestExtractRejectsNonZip(t *testing.T) {
	r := bytes.NewReader([]byte("%PDF-1.7"))
	if _, err := (EPubMetadataExtractor{}).Extract(t.Context(), r, r.Size()); err == nil {
		t.Fatal("got nil error, want one")
	}
}

func TestExtractAccessibilityOfEPUB3(t *testing.T) {
	md := extract(t, `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Dom Casmurro</dc:title>
    <meta property="schema:accessMode">textual</meta>
    <meta property="schema:accessMode">visual</meta>
    <meta property="schema:accessModeSufficient">textual</meta>
    <meta property="schema:accessModeSufficient">textual,visual</meta>
    <meta property="schema:accessibilityFeature">tableOfContents</meta>
    <meta property="schema:accessibilityFeature">alternativeText</meta>
    <meta property="schema:accessibilityHazard">none</meta>
    <meta property="schema:accessibilitySummary">Texto com títulos
      e sumário.</meta>
    <meta property="dcterms:conformsTo">EPUB Accessibility 1.1 - WCAG 2.2 Level AA</meta>
    <meta property="a11y:certifiedBy" id="certifier">Biblioteca Nacional</meta>
    <meta property="a11y:certifierCredential" refines="#certifier">Selo de acessibilidade</meta>
    <link rel="a11y:certifierReport" refines="#certifier" href="https://example.org/report"/>
    <meta property="schema:accessMode" refines="#figure">visual</meta>
  </metadata>
</package>`)
	want := documents.Accessibility{
		AccessModes:           []string{"textual", "visual"},
		AccessModesSufficient: [][]string{{"textual"}, {"textual", "visual"}},
		Features:              []string{"tableOfContents", "alternativeText"},
		Hazards:               []string{"none"},
		Summary:               "Texto com títulos e sumário.",
		ConformsTo:            []string{"EPUB Accessibility 1.1 - WCAG 2.2 Level AA"},
		CertifiedBy:           "Biblioteca Nacional",
		CertifierCredential:   "Selo de acessibilidade",
		CertifierReport:       "https://example.org/report",
	}
	if !reflect.DeepEqual(md.Accessibility, want) {
		t.Errorf("Accessibility =\n%+v\nwant\n%+v", md.Accessibility, want)
	}
}

func TestExtractAccessibilityOfEPUB2(t *testing.T) {
	md := extract(t, `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="2.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf">
    <dc:title>Dom Casmurro</dc:title>
    <meta name="schema:accessMode" content="textual"/>
    <meta name="schema:accessibilityHazard" content="noFlashingHazard"/>
    <link rel="dcterms:conformsTo" href="http://www.idpf.org/epub/a11y/accessibility-20170105.html#wcag-aa"/>
    <link rel="a11y:certifierReport" href="javascript:alert(1)"/>
  </metadata>
</package>`)
	want := documents.Accessibility{
		AccessModes: []string{"textual"},
		Hazards:     []string{"noFlashingHazard"},
		ConformsTo:  []string{"http://www.idpf.org/epub/a11y/accessibility-20170105.html#wcag-aa"},
	}
	if !reflect.DeepEqual(md.Accessibility, want) {
		t.Errorf("Accessibility = %+v, want %+v", md.Accessibility, want)
	}
}
