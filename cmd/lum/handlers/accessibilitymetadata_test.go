package handlers

import (
	"fmt"
	"reflect"
	"testing"

	"lum/internal/domain/auth"
)

// accessibleEPUB builds an EPUB whose package says how it can be read, with
// the metas given.
func accessibleEPUB(t *testing.T, title, metas string) []byte {
	t.Helper()
	return readableEPUB(t, map[string]string{"content.opf": fmt.Sprintf(`<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="id">%s</dc:identifier>
    <dc:title>%s</dc:title>
    <dc:creator>Machado de Assis</dc:creator>
    <dc:language>pt-BR</dc:language>
    %s
  </metadata>
  <manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest>
  <spine><itemref idref="c1"/></spine>
</package>`, title, title, metas)})
}

type accessibilityBody struct {
	AccessModes           []string   `json:"access_modes"`
	AccessModesSufficient [][]string `json:"access_modes_sufficient"`
	Features              []string
	Hazards               []string
	Summary               string
	ConformsTo            []string `json:"conforms_to"`
	CertifiedBy           string   `json:"certified_by"`
}

type documentAccessibilityBody struct {
	Manifestation *struct {
		Id            string
		Accessibility *accessibilityBody
	}
}

func TestTheAccessibilityAFileDeclaresIsKeptAndFilteredBy(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)

	dom := uploadEPUB(t, api, machado, accessibleEPUB(t, "Dom Casmurro", `
    <meta property="schema:accessMode">textual</meta>
    <meta property="schema:accessModeSufficient">textual</meta>
    <meta property="schema:accessibilityFeature">tableOfContents</meta>
    <meta property="schema:accessibilityFeature">sparkles</meta>
    <meta property="schema:accessibilityHazard">none</meta>
    <meta property="schema:accessibilitySummary">Texto com títulos e sumário.</meta>
    <meta property="dcterms:conformsTo">EPUB Accessibility 1.1 - WCAG 2.2 Level AA</meta>
    <meta property="a11y:certifiedBy">Biblioteca Nacional</meta>`)).Id
	narrated := uploadEPUB(t, api, machado, accessibleEPUB(t, "Quincas Borba", `
    <meta property="schema:accessModeSufficient">textual,visual</meta>
    <meta property="schema:accessibilityFeature">synchronizedAudioText</meta>
    <meta property="schema:accessibilityHazard">flashing</meta>`)).Id
	silent := uploadEPUB(t, api, machado, accessibleEPUB(t, "Helena", "")).Id

	got := decode[documentAccessibilityBody](t, api.Get("/documents/"+dom, machado))
	want := &accessibilityBody{
		AccessModes:           []string{"textual"},
		AccessModesSufficient: [][]string{{"textual"}},
		Features:              []string{"tableOfContents"},
		Hazards:               []string{"none"},
		Summary:               "Texto com títulos e sumário.",
		ConformsTo:            []string{"EPUB Accessibility 1.1 - WCAG 2.2 Level AA"},
		CertifiedBy:           "Biblioteca Nacional",
	}
	if got.Manifestation == nil || !reflect.DeepEqual(got.Manifestation.Accessibility, want) {
		t.Errorf("accessibility of Dom Casmurro = %+v, want %+v", got.Manifestation, want)
	}
	if full := decode[struct{ Accessibility *accessibilityBody }](t, api.Get("/manifestations/"+got.Manifestation.Id, machado)); !reflect.DeepEqual(full.Accessibility, want) {
		t.Errorf("accessibility of the edition = %+v, want %+v", full.Accessibility, want)
	}
	if none := decode[documentAccessibilityBody](t, api.Get("/documents/"+silent, machado)); none.Manifestation == nil || none.Manifestation.Accessibility != nil {
		t.Errorf("an edition that says nothing shows %+v, want no accessibility", none.Manifestation)
	}

	for _, tt := range []struct {
		query string
		want  []string
	}{
		{"?reading=without_sight", []string{dom}},
		{"?reading=audio", []string{narrated}},
		{"?reading=without_sight&reading=audio", []string{narrated, dom}},
		{"?hazards=none", []string{dom}},
		{"?reading=audio&hazards=none", nil},
		{"?not_reading=without_sight", []string{silent, narrated}},
		{"?not_reading=without_sight&not_reading=audio", []string{silent}},
		{"?not_hazards=none", []string{silent, narrated}},
		{"?reading=audio&not_hazards=none", []string{narrated}},
	} {
		listed := decode[page[idBody]](t, api.Get("/documents"+tt.query, machado))
		var ids []string
		for _, item := range listed.Items {
			ids = append(ids, item.Id)
		}
		if !reflect.DeepEqual(ids, tt.want) {
			t.Errorf("documents%s = %v, want %v", tt.query, ids, tt.want)
		}
	}
}

func TestAnEditionUploadedAgainLearnsItsAccessibilityOnce(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	edition := func(metas string) []byte {
		return readableEPUB(t, map[string]string{"content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="id">urn:isbn:9788535911664</dc:identifier>
    <dc:title>Dom Casmurro</dc:title>
    ` + metas + `
  </metadata>
  <manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest>
  <spine><itemref idref="c1"/></spine>
</package>`})
	}

	first := uploadEPUB(t, api, machado, edition(""))
	second := uploadEPUB(t, api, machado, edition(`<meta property="schema:accessibilityHazard">none</meta>`))
	third := uploadEPUB(t, api, machado, edition(`<meta property="schema:accessibilityHazard">flashing</meta>`))
	if first.Manifestation == nil || second.Manifestation == nil || third.Manifestation == nil ||
		second.Manifestation.Id != first.Manifestation.Id || third.Manifestation.Id != first.Manifestation.Id {
		t.Fatalf("the three uploads should share one edition: %+v %+v %+v", first.Manifestation, second.Manifestation, third.Manifestation)
	}
	got := decode[documentAccessibilityBody](t, api.Get("/documents/"+first.Id, machado))
	if got.Manifestation.Accessibility == nil || !reflect.DeepEqual(got.Manifestation.Accessibility.Hazards, []string{"none"}) {
		t.Errorf("accessibility = %+v, want the first file that declared it, with no hazards", got.Manifestation.Accessibility)
	}
}
