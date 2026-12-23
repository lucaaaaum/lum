package epub

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1"
	"errors"
	"image"
	"image/png"
	"reflect"
	"strings"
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

func pngOf(t *testing.T, width, height int) string {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func page(head, body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">
<head><title>Dom Casmurro</title>` + head + `</head>
<body>` + body + `</body></html>`
}

const domOPF = `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="uid">urn:uuid:12345678-9abc-def0-1234-56789abcdef0</dc:identifier>
    <dc:title>Dom Casmurro</dc:title>
    <dc:language> pt-BR </dc:language>
    <dc:language>en</dc:language>
    <meta property="dcterms:modified">2026-12-20T00:00:00Z</meta>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="c1" href="text/chapter%201.xhtml" media-type="application/xhtml+xml"/>
    <item id="c2" href="text/chapter2.xhtml" media-type="application/xhtml+xml"/>
    <item id="notes" href="text/notes.xhtml" media-type="application/xhtml+xml"/>
    <item id="style" href="styles/book.css" media-type="text/css"/>
    <item id="font" href="fonts/serif.otf" media-type="font/otf"/>
    <item id="portrait" href="images/capitu.png" media-type="image/png"/>
    <item id="script" href="scripts/app.js" media-type="application/javascript"/>
  </manifest>
  <spine page-progression-direction="ltr">
    <itemref idref="c1"/>
    <itemref idref="missing"/>
    <itemref idref="c2"/>
    <itemref idref="c1"/>
    <itemref idref="notes" linear="no"/>
  </spine>
</package>`

// dom builds the book every test reads unless it needs another: Machado de
// Assis's Dom Casmurro, with two chapters, notes outside the linear reading
// order, a stylesheet with a font and an image.
func dom(t *testing.T, overrides map[string]string) *bytes.Reader {
	t.Helper()
	files := map[string]string{
		"META-INF/container.xml": testContainer,
		"OEBPS/content.opf":      domOPF,
		"OEBPS/nav.xhtml": page("", `<nav epub:type="landmarks"><ol><li><a href="text/notes.xhtml">Notes</a></li></ol></nav>
<nav epub:type="toc"><ol>
  <li><a href="text/chapter%201.xhtml">I. Do título</a>
    <ol><li><a href="text/chapter2.xhtml#ii">II.  Do
      livro</a></li></ol>
  </li>
  <li><span>Appendix</span><ol><li><a href="https://example.org/">Elsewhere</a></li></ol></li>
  <li><a href="text/missing.xhtml"></a></li>
</ol></nav>`),
		"OEBPS/text/chapter 1.xhtml": page(`<link rel="stylesheet" type="text/css" href="../styles/book.css"/>`,
			`<h1>Do título</h1>
<p>Uma   noite destas,
vindo da cidade.</p>
<img src="../images/capitu.png" alt="Capitu"/>`),
		"OEBPS/text/chapter2.xhtml": page("", `<p id="ii">Agora que expliquei o título.</p>`),
		"OEBPS/text/notes.xhtml":    page("", `<p>Notes.</p>`),
		"OEBPS/styles/book.css":     `@font-face { font-family: Serif; src: url("../fonts/serif.otf") } body { font-family: Serif !important }`,
		"OEBPS/fonts/serif.otf":     "font",
		"OEBPS/images/capitu.png":   pngOf(t, 40, 30),
		"OEBPS/scripts/app.js":      "alert(1)",
	}
	for name, content := range overrides {
		files[name] = content
	}
	return buildEPUB(t, files)
}

func TestPublication(t *testing.T) {
	r := dom(t, nil)
	got, err := NewFormat().Publication(t.Context(), r, r.Size())
	if err != nil {
		t.Fatalf("Publication: %v", err)
	}
	want := &documents.Publication{
		Layout:    documents.LayoutReflowable,
		Direction: documents.DirectionLeftToRight,
		Language:  "pt-BR",
		ReadingOrder: []documents.Unit{
			{Id: "c1", MediaType: "application/xhtml+xml", Linear: true, Characters: 45, Resources: []string{"style", "font", "portrait"}},
			{Id: "c2", MediaType: "application/xhtml+xml", Linear: true, Characters: 29},
			{Id: "notes", MediaType: "application/xhtml+xml", Linear: false, Characters: 6},
		},
		TableOfContents: []documents.Heading{
			{Title: "I. Do título", UnitId: "c1", Children: []documents.Heading{
				{Title: "II. Do livro", UnitId: "c2", Fragment: "ii"},
			}},
			{Title: "Appendix", Children: []documents.Heading{{Title: "Elsewhere"}}},
		},
		Resources: []documents.Resource{
			{Id: "style", MediaType: "text/css", Loading: documents.LoadingEager},
			{Id: "font", MediaType: "font/otf", Loading: documents.LoadingEager},
			{Id: "portrait", MediaType: "image/png", Width: 40, Height: 30, Loading: documents.LoadingLazy},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Publication =\n%+v\nwant\n%+v", got, want)
	}
}

func TestPublicationLayoutAndDirection(t *testing.T) {
	tests := []struct {
		meta, direction string
		wantLayout      documents.Layout
		wantDirection   documents.Direction
	}{
		{`<meta property="rendition:layout">pre-paginated</meta>`, `page-progression-direction="rtl"`, documents.LayoutFixed, documents.DirectionRightToLeft},
		{`<meta property="rendition:layout">reflowable</meta>`, ``, documents.LayoutReflowable, documents.DirectionAuto},
	}
	for _, tt := range tests {
		r := buildEPUB(t, map[string]string{
			"META-INF/container.xml": testContainer,
			"OEBPS/content.opf": `<package xmlns="http://www.idpf.org/2007/opf"><metadata>` + tt.meta + `</metadata>
<manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest>
<spine ` + tt.direction + `><itemref idref="c1"/></spine></package>`,
			"OEBPS/c1.xhtml": page("", "<p>Capitu</p>"),
		})
		got, err := NewFormat().Publication(t.Context(), r, r.Size())
		if err != nil {
			t.Fatalf("Publication: %v", err)
		}
		if got.Layout != tt.wantLayout || got.Direction != tt.wantDirection {
			t.Errorf("layout, direction = %s, %s; want %s, %s", got.Layout, got.Direction, tt.wantLayout, tt.wantDirection)
		}
	}
}

func TestPublicationReadsTheNCXWithoutANavigationDocument(t *testing.T) {
	r := buildEPUB(t, map[string]string{
		"META-INF/container.xml": testContainer,
		"OEBPS/content.opf": `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata/>
<manifest>
  <item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>
  <item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>
  <item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/>
</manifest>
<spine toc="ncx"><itemref idref="c1"/><itemref idref="c2"/></spine></package>`,
		"OEBPS/toc.ncx": `<?xml version="1.0"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1"><navMap>
  <navPoint id="p1"><navLabel><text>Capítulo I</text></navLabel><content src="c1.xhtml"/>
    <navPoint id="p2"><navLabel><text>Seção</text></navLabel><content src="c2.xhtml#s"/></navPoint>
  </navPoint>
  <navPoint id="p3"><content src="c2.xhtml"/></navPoint>
</navMap></ncx>`,
		"OEBPS/c1.xhtml": page("", "<p>I</p>"),
		"OEBPS/c2.xhtml": page("", "<p>II</p>"),
	})
	got, err := NewFormat().Publication(t.Context(), r, r.Size())
	if err != nil {
		t.Fatalf("Publication: %v", err)
	}
	want := []documents.Heading{{Title: "Capítulo I", UnitId: "c1", Children: []documents.Heading{
		{Title: "Seção", UnitId: "c2", Fragment: "s"},
	}}}
	if !reflect.DeepEqual(got.TableOfContents, want) {
		t.Errorf("TableOfContents = %+v, want %+v", got.TableOfContents, want)
	}
}

func TestPublicationWithoutTableOfContents(t *testing.T) {
	r := buildEPUB(t, map[string]string{
		"META-INF/container.xml": testContainer,
		"OEBPS/content.opf": `<package xmlns="http://www.idpf.org/2007/opf"><metadata/>
<manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>
<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
<item id="cover" href="cover.jpg" media-type="image/jpeg"/></manifest>
<spine><itemref idref="c1"/><itemref idref="cover"/></spine></package>`,
		"OEBPS/c1.xhtml":  page("", "<p>I</p>"),
		"OEBPS/nav.xhtml": page("", "<nav><p>Nothing listed</p></nav>"),
		"OEBPS/cover.jpg": "not really an image",
	})
	got, err := NewFormat().Publication(t.Context(), r, r.Size())
	if err != nil {
		t.Fatalf("Publication: %v", err)
	}
	if got.TableOfContents != nil {
		t.Errorf("TableOfContents = %+v, want none", got.TableOfContents)
	}
	if cover := got.ReadingOrder[1]; cover.MediaType != "image/jpeg" || cover.Characters != 0 {
		t.Errorf("cover unit = %+v", cover)
	}
}

func TestUnitRewritesTheDocument(t *testing.T) {
	r := dom(t, map[string]string{
		"OEBPS/text/chapter 1.xhtml": `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" xmlns:xlink="http://www.w3.org/1999/xlink">
<head>
<title>Dom Casmurro</title>
<base href="https://example.org/"/>
<meta http-equiv="refresh" content="0; url=https://example.org/"/>
<meta charset="utf-8"/>
<link rel="stylesheet" href="../styles/book.css" media="screen"/>
<link rel="icon" href="../images/capitu.png"/>
<link rel="stylesheet" href="https://example.org/remote.css"/>
<script src="../scripts/app.js"></script>
<style>p > em { color: red !important; background: url(../images/capitu.png) }</style>
</head>
<body onload="steal()">
<!-- a comment -->
<section epub:type="chapter" xml:lang="pt-BR" xml:base="../">
<p style="font-size: 2em ! important" onclick="steal()">Uma &amp; noite&nbsp;destas.</p>
<a href="javascript:steal()">bad</a>
<a href="https://example.org/a?b=1&amp;c=2">site</a>
<a href="chapter2.xhtml#ii">next</a>
<a href="chapter2.xhtml">next chapter</a>
<a href="#top">top</a>
<a href="../images/capitu.png">not a unit</a>
<img src="../images/capitu.png" alt="Capitu"/>
<img src="../images/capitu.png" width="10"/>
<img src="https://example.org/pixel.gif"/>
<img src="data:image/gif;base64,R0lGODlhAQABAAAAACw="/>
<img srcset="../images/capitu.png 1x, ../images/missing.png 2x"/>
<img srcset="https://example.org/a.png 1x"/>
<video src="../images/capitu.png" poster="../images/capitu.png"></video>
<object data="../images/capitu.png"></object>
<iframe src="chapter2.xhtml"></iframe>
<form action="https://example.org/"><input formaction="https://example.org/"/></form>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:ibooks="http://vocabulary.itunes.apple.com/rdf/ibooks/vocabulary-extensions-1.0">
  <image xlink:href="../images/capitu.png" ibooks:scale="1"/>
  <use href="#shape"/>
  <a xlink:href="chapter2.xhtml"><text>link</text></a>
  <set attributeName="href" to="javascript:steal()"/>
  <script>steal()</script>
</svg>
</section>
</body>
</html>`,
	})
	got, err := NewFormat().Unit(t.Context(), r, r.Size(), "c1")
	if err != nil {
		t.Fatalf("Unit: %v", err)
	}
	want := `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml">
<head>
<title>Dom Casmurro</title>


<meta charset="utf-8"/>
<link rel="stylesheet" data-lum-href="style" media="screen"/>



<style>@layer publisher {
p &gt; em { color: red ; background: url("lum:portrait") }
}
</style>
</head>
<body>

<section xmlns:epub="http://www.idpf.org/2007/ops" epub:type="chapter" xml:lang="pt-BR">
<p style="font-size: 2em ">Uma &amp; noite` + " " + `destas.</p>
<a>bad</a>
<a href="https://example.org/a?b=1&amp;c=2">site</a>
<a href="#ii" data-lum-unit="c2" data-lum-fragment="ii">next</a>
<a href="#" data-lum-unit="c2">next chapter</a>
<a href="#top">top</a>
<a>not a unit</a>
<img data-lum-src="portrait" alt="Capitu" width="40" height="30"/>
<img data-lum-src="portrait" width="10"/>
<img/>
<img src="data:image/gif;base64,R0lGODlhAQABAAAAACw="/>
<img data-lum-srcset="portrait 1x"/>
<img/>
<video data-lum-src="portrait" data-lum-poster="portrait"/>
<object data-lum-data="portrait"/>

<form><input/></form>
<svg xmlns="http://www.w3.org/2000/svg">
  <image data-lum-href="portrait" xmlns:ns1="http://vocabulary.itunes.apple.com/rdf/ibooks/vocabulary-extensions-1.0" ns1:scale="1" width="40" height="30"/>
  <use href="#shape"/>
  <a href="#" data-lum-unit="c2"><text>link</text></a>
` + "  \n  \n" + `</svg>
</section>
</body>
</html>`
	if string(got.Body) != want {
		t.Errorf("Unit =\n%s\nwant\n%s", got.Body, want)
	}
	if got.MediaType != "application/xhtml+xml" {
		t.Errorf("MediaType = %q", got.MediaType)
	}
}

func TestUnitReadsLegacyEncodings(t *testing.T) {
	latin1 := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n<html xmlns=\"http://www.w3.org/1999/xhtml\"><body><p>Cora\xe7\xe3o</p></body></html>"
	r := dom(t, map[string]string{"OEBPS/text/chapter2.xhtml": latin1})
	got, err := NewFormat().Unit(t.Context(), r, r.Size(), "c2")
	if err != nil {
		t.Fatalf("Unit: %v", err)
	}
	if !strings.Contains(string(got.Body), "<p>Coração</p>") {
		t.Errorf("Unit = %s", got.Body)
	}
}

func TestUnitAndResourceRefuseWhatIsNotThere(t *testing.T) {
	r := dom(t, nil)
	tests := []struct {
		name string
		read func() (*documents.Content, error)
	}{
		{"unknown unit", func() (*documents.Content, error) { return NewFormat().Unit(t.Context(), r, r.Size(), "c9") }},
		{"resource as unit", func() (*documents.Content, error) { return NewFormat().Unit(t.Context(), r, r.Size(), "portrait") }},
		{"unknown resource", func() (*documents.Content, error) { return NewFormat().Resource(t.Context(), r, r.Size(), "c9") }},
		{"script", func() (*documents.Content, error) { return NewFormat().Resource(t.Context(), r, r.Size(), "script") }},
	}
	for _, tt := range tests {
		if _, err := tt.read(); !errors.Is(err, documents.ErrNotInPublication) {
			t.Errorf("%s: err = %v, want ErrNotInPublication", tt.name, err)
		}
	}
}

func TestResource(t *testing.T) {
	r := dom(t, nil)
	tests := []struct {
		id        string
		mediaType string
		body      string
	}{
		{"style", "text/css", "@layer publisher {\n@font-face { font-family: Serif; src: url(\"lum:font\") } body { font-family: Serif  }\n}\n"},
		{"font", "font/otf", "font"},
		{"c2", "application/xhtml+xml", ""},
	}
	for _, tt := range tests {
		got, err := NewFormat().Resource(t.Context(), r, r.Size(), tt.id)
		if err != nil {
			t.Fatalf("Resource(%s): %v", tt.id, err)
		}
		if got.MediaType != tt.mediaType || tt.body != "" && string(got.Body) != tt.body {
			t.Errorf("Resource(%s) = %s %q, want %s %q", tt.id, got.MediaType, got.Body, tt.mediaType, tt.body)
		}
	}
}

func TestCover(t *testing.T) {
	manifest := func(items, metas string) string {
		return `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Dom Casmurro</dc:title>` + metas + `</metadata>
  <manifest>
    <item id="c1" href="text/chapter%201.xhtml" media-type="application/xhtml+xml"/>
    <item id="portrait" href="images/capitu.png" media-type="image/png"/>
    <item id="front" href="images/front.png" media-type="image/png"/>
    <item id="cover-page" href="text/cover.xhtml" media-type="application/xhtml+xml"/>
    ` + items + `
  </manifest>
  <spine><itemref idref="c1"/></spine>
</package>`
	}
	front := pngOf(t, 600, 900)
	tests := []struct {
		name string
		opf  string
		want string
	}{
		{"EPUB 3 cover-image", manifest(`<item id="art" href="images/art.png" media-type="image/png" properties="cover-image"/>`, `<meta name="cover" content="front"/>`), "art"},
		{"EPUB 2 cover meta", manifest("", `<meta name="cover" content=" front "/>`), "front"},
		{"cover meta naming no image", manifest(`<item id="cover.jpg" href="images/Cover.JPG" media-type="image/jpeg"/>`, `<meta name="cover" content="cover-page"/>`), "cover.jpg"},
		{"image named after the cover", manifest(`<item id="i9" href="images/cover-art.png" media-type="image/png"/>`, ""), "i9"},
		{"none", manifest("", ""), ""},
	}
	bodies := map[string]string{"art": pngOf(t, 10, 15), "front": front, "cover.jpg": "jpeg", "i9": pngOf(t, 20, 30)}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := dom(t, map[string]string{
				"OEBPS/content.opf":          tt.opf,
				"OEBPS/images/art.png":       bodies["art"],
				"OEBPS/images/front.png":     front,
				"OEBPS/images/Cover.JPG":     "jpeg",
				"OEBPS/images/cover-art.png": bodies["i9"],
			})
			got, err := NewFormat().Cover(t.Context(), r, r.Size())
			if tt.want == "" {
				if !errors.Is(err, documents.ErrNotInPublication) {
					t.Fatalf("err = %v, want ErrNotInPublication", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(got.Body) != bodies[tt.want] || !strings.HasPrefix(got.MediaType, "image/") {
				t.Errorf("cover = %s of %d bytes, want %s", got.MediaType, len(got.Body), tt.want)
			}
		})
	}

	if _, err := NewFormat().Cover(t.Context(), bytes.NewReader([]byte("not a zip")), 9); !errors.Is(err, documents.ErrUnreadable) {
		t.Errorf("err = %v, want ErrUnreadable", err)
	}
}

func TestResourceRestoresObfuscatedFonts(t *testing.T) {
	font := strings.Repeat("abcdefgh", 200)
	uniqueId := "urn:uuid:12345678-9abc-def0-1234-56789abcdef0"
	idpf := sha1.Sum([]byte(uniqueId))
	adobe := []byte{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0}
	tests := []struct {
		algorithm string
		key       []byte
		length    int
	}{
		{idpfObfuscation, idpf[:], 1040},
		{adobeObfuscation, adobe, 1024},
	}
	for _, tt := range tests {
		obfuscated := []byte(font)
		xorPrefix(tt.key, tt.length)(obfuscated)
		r := dom(t, map[string]string{
			"OEBPS/fonts/serif.otf": string(obfuscated),
			"META-INF/encryption.xml": `<encryption xmlns="urn:oasis:names:tc:opendocument:xmlns:container" xmlns:enc="http://www.w3.org/2001/04/xmlenc#">
<enc:EncryptedData><enc:EncryptionMethod Algorithm="` + tt.algorithm + `"/>
<enc:CipherData><enc:CipherReference URI="OEBPS/fonts/serif.otf"/></enc:CipherData></enc:EncryptedData>
<enc:EncryptedData><enc:EncryptionMethod Algorithm="` + tt.algorithm + `"/>
<enc:CipherData><enc:CipherReference URI="https://example.org/font.otf"/></enc:CipherData></enc:EncryptedData>
</encryption>`,
		})
		got, err := NewFormat().Resource(t.Context(), r, r.Size(), "font")
		if err != nil {
			t.Fatalf("Resource: %v", err)
		}
		if string(got.Body) != font {
			t.Errorf("%s: font not restored", tt.algorithm)
		}
	}
}

func TestEncryptedFilesAreUnreadable(t *testing.T) {
	encrypted := func(algorithm, path string) string {
		return `<encryption xmlns="urn:oasis:names:tc:opendocument:xmlns:container" xmlns:enc="http://www.w3.org/2001/04/xmlenc#">
<enc:EncryptedData><enc:EncryptionMethod Algorithm="` + algorithm + `"/>
<enc:CipherData><enc:CipherReference URI="` + path + `"/></enc:CipherData></enc:EncryptedData></encryption>`
	}
	tests := []struct {
		name  string
		files map[string]string
		read  func(r *bytes.Reader) error
	}{
		{
			"DRM on a chapter",
			map[string]string{"META-INF/encryption.xml": encrypted("http://www.w3.org/2001/04/xmlenc#aes128-cbc", "OEBPS/text/chapter2.xhtml")},
			func(r *bytes.Reader) error { _, err := NewFormat().Publication(t.Context(), r, r.Size()); return err },
		},
		{
			"Adobe obfuscation without a UUID",
			map[string]string{
				"META-INF/encryption.xml": encrypted(adobeObfuscation, "OEBPS/fonts/serif.otf"),
				"OEBPS/content.opf":       strings.Replace(domOPF, "urn:uuid:12345678-9abc-def0-1234-56789abcdef0", "isbn:9788535911664", 1),
			},
			func(r *bytes.Reader) error {
				_, err := NewFormat().Resource(t.Context(), r, r.Size(), "font")
				return err
			},
		},
		{
			"unreadable declarations",
			map[string]string{"META-INF/encryption.xml": "<encryption"},
			func(r *bytes.Reader) error {
				_, err := NewFormat().Resource(t.Context(), r, r.Size(), "font")
				return err
			},
		},
	}
	for _, tt := range tests {
		if err := tt.read(dom(t, tt.files)); !errors.Is(err, documents.ErrUnreadable) {
			t.Errorf("%s: err = %v, want ErrUnreadable", tt.name, err)
		}
	}
}

func TestUnreadableFiles(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{"no container", map[string]string{"mimetype": "application/epub+zip"}},
		{"no package document", map[string]string{"META-INF/container.xml": `<container><rootfiles/></container>`}},
		{"package document missing", map[string]string{"META-INF/container.xml": testContainer}},
		{"broken package document", map[string]string{"META-INF/container.xml": testContainer, "OEBPS/content.opf": "<package"}},
		{"broken chapter", map[string]string{
			"META-INF/container.xml": testContainer,
			"OEBPS/content.opf": `<package xmlns="http://www.idpf.org/2007/opf"><manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest>
<spine><itemref idref="c1"/></spine></package>`,
			"OEBPS/c1.xhtml": "<html><body><p>Capitu",
		}},
		{"chapter missing", map[string]string{
			"META-INF/container.xml": testContainer,
			"OEBPS/content.opf": `<package xmlns="http://www.idpf.org/2007/opf"><manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest>
<spine><itemref idref="c1"/></spine></package>`,
		}},
	}
	for _, tt := range tests {
		r := buildEPUB(t, tt.files)
		if _, err := NewFormat().Publication(t.Context(), r, r.Size()); !errors.Is(err, documents.ErrUnreadable) {
			t.Errorf("%s: err = %v, want ErrUnreadable", tt.name, err)
		}
	}
	notZip := bytes.NewReader([]byte("not an archive"))
	for _, read := range []func() error{
		func() error { _, err := NewFormat().Publication(t.Context(), notZip, notZip.Size()); return err },
		func() error { _, err := NewFormat().Unit(t.Context(), notZip, notZip.Size(), "c1"); return err },
		func() error { _, err := NewFormat().Resource(t.Context(), notZip, notZip.Size(), "c1"); return err },
	} {
		if err := read(); !errors.Is(err, documents.ErrUnreadable) {
			t.Errorf("err = %v, want ErrUnreadable", err)
		}
	}
}

func TestPublicationStopsWhenTheContextEnds(t *testing.T) {
	r := dom(t, nil)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := NewFormat().Publication(ctx, r, r.Size()); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}
