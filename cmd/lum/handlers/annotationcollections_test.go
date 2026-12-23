package handlers

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	appannotations "lum/internal/application/annotations"
	"lum/internal/domain/auth"
)

const collectionsPath = "/users/me/annotation-collections"

type collectionBody struct {
	Id              string
	Name            string
	Color           string
	AnnotationCount int `json:"annotation_count"`
}

type collectedBody struct {
	annotationBody
	Collections []collectionBody
	Document    struct {
		Id               string
		OriginalFilename string `json:"original_filename"`
		Manifestation    *struct {
			Title   string
			Authors []struct{ Name string }
		}
	}
}

func createCollection(t *testing.T, api humatest.TestAPI, user, name, color string) collectionBody {
	t.Helper()
	response := api.Post(collectionsPath, user, map[string]any{"name": name, "color": color})
	expectStatus(t, response, http.StatusCreated)
	return decode[collectionBody](t, response)
}

func collectionNames(t *testing.T, api humatest.TestAPI, user, query string) string {
	t.Helper()
	response := api.Get(collectionsPath+query, user)
	expectStatus(t, response, http.StatusOK)
	var names []string
	for _, item := range decode[page[collectionBody]](t, response).Items {
		names = append(names, item.Name)
	}
	return strings.Join(names, ",")
}

func TestAUserKeepsAnnotationCollections(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)

	review := createCollection(t, api, capitu, "  A revisar ", "#FFC800")
	if review.Name != "A revisar" || review.Color != "#ffc800" || review.AnnotationCount != 0 {
		t.Errorf("collection = %+v, want it trimmed, in lowercase and empty", review)
	}
	createCollection(t, api, capitu, "Érros ortográficos", "#d0021b")
	createCollection(t, api, admin, "A revisar", "#000000")

	expectStatus(t, api.Post(collectionsPath, capitu, map[string]any{"name": "A revisar", "color": "#000000"}), http.StatusConflict)
	for _, invalid := range []map[string]any{
		{"name": "Frases", "color": "red"},
		{"name": "Frases", "color": "#ffc80"},
		{"name": "Frases"},
		{"name": "", "color": "#ffc800"},
		{"name": "   ", "color": "#ffc800"},
	} {
		expectStatus(t, api.Post(collectionsPath, capitu, invalid), http.StatusUnprocessableEntity)
	}

	if got := collectionNames(t, api, capitu, ""); got != "A revisar,Érros ortográficos" {
		t.Errorf("collections = %q, want capitu's alone, by name", got)
	}
	if got := collectionNames(t, api, capitu, "?q=erros"); got != "Érros ortográficos" {
		t.Errorf("collections = %q, want the name found without its accent", got)
	}

	path := collectionsPath + "/" + review.Id
	changed := decode[collectionBody](t, api.Patch(path, capitu, map[string]any{"color": "#00AA00"}))
	if changed.Name != "A revisar" || changed.Color != "#00aa00" {
		t.Errorf("collection = %+v, want the new color and the same name", changed)
	}
	expectStatus(t, api.Patch(path, capitu, map[string]any{"name": "Érros ortográficos"}), http.StatusConflict)

	expectStatus(t, api.Get(path, admin), http.StatusNotFound)
	expectStatus(t, api.Get(path+"/annotations", admin), http.StatusNotFound)
	expectStatus(t, api.Patch(path, admin, map[string]any{"name": "Mine"}), http.StatusNotFound)
	expectStatus(t, api.Delete(path, admin), http.StatusNotFound)

	if got := decode[collectionBody](t, api.Get(path, capitu)); got != changed {
		t.Errorf("collection = %+v, want %+v", got, changed)
	}
	expectStatus(t, api.Delete(path, capitu), http.StatusNoContent)
	expectStatus(t, api.Get(path, capitu), http.StatusNotFound)
}

func collectionsOf(t *testing.T, api humatest.TestAPI, user, documentId, annotationId string) string {
	t.Helper()
	for _, item := range decode[page[collectedBody]](t, api.Get(annotationsOf(documentId), user)).Items {
		if item.Id == annotationId {
			return namesOf(item.Collections)
		}
	}
	t.Fatalf("annotation %s is not listed", annotationId)
	return ""
}

func namesOf(collections []collectionBody) string {
	var names []string
	for _, c := range collections {
		names = append(names, c.Name)
	}
	return strings.Join(names, ",")
}

func TestHighlightsGoInTheirUsersCollections(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := upload(t, api, machado, map[string]string{"visibility": "public"})
	phrases := createCollection(t, api, machado, "Frases", "#4a90c2")
	review := createCollection(t, api, machado, "A revisar", "#d0021b")
	context := createCollection(t, api, machado, "Contexto", "#3e9b4f")
	foreign := createCollection(t, api, capitu, "De Capitu", "#000000")

	marked := annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{phrases.Id, review.Id, phrases.Id}, "visibility": "public", "body": "phrase"}))
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.2, map[string]any{"body": "loose"}))
	path := annotationsOf(doc.Id) + "/" + marked.Id

	if got := collectionsOf(t, api, machado, doc.Id, marked.Id); got != "Frases,A revisar" {
		t.Errorf("collections = %q, want Frases and A revisar, in that order and once each", got)
	}
	listed := decode[page[collectedBody]](t, api.Get(annotationsOf(doc.Id), machado)).Items[0].Collections
	if len(listed) == 0 || listed[0].Color != "#4a90c2" {
		t.Errorf("collections = %+v, want their colors", listed)
	}
	if got := collectionsOf(t, api, capitu, doc.Id, marked.Id); got != "" {
		t.Errorf("capitu sees the collections %q, want them kept from her", got)
	}
	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id)+"?collection_id="+phrases.Id+"&collection_id="+review.Id, machado))); !reflect.DeepEqual(got, []string{"phrase"}) {
		t.Errorf("annotations in the collections = %q, want the one in Frases, once", got)
	}
	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id)+"?collection_id="+phrases.Id, capitu))); len(got) != 0 {
		t.Errorf("capitu finds %q by machado's collection, want nothing", got)
	}

	if kept := decode[collectedBody](t, api.Patch(path, machado, map[string]any{"body": "note"})); namesOf(kept.Collections) != "Frases,A revisar" {
		t.Errorf("collections = %q, want them kept when only the note changes", namesOf(kept.Collections))
	}
	if regrouped := decode[collectedBody](t, api.Patch(path, machado, map[string]any{"collection_ids": []string{context.Id, review.Id}})); namesOf(regrouped.Collections) != "A revisar,Contexto" {
		t.Errorf("collections = %q, want A revisar kept in its place and Contexto added after it", namesOf(regrouped.Collections))
	}
	if got := collectionsOf(t, api, machado, doc.Id, marked.Id); got != "A revisar,Contexto" {
		t.Errorf("collections = %q, want the new ones saved", got)
	}
	if got := decode[collectionBody](t, api.Get(collectionsPath+"/"+phrases.Id, machado)); got.AnnotationCount != 0 {
		t.Errorf("count of Frases = %d, want the highlight gone from it", got.AnnotationCount)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"collection_ids": []string{phrases.Id}, "clear": []string{"collections"}}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(path, machado, map[string]any{"collection_ids": []string{review.Id, foreign.Id}}), http.StatusUnprocessableEntity)
	if got := collectionsOf(t, api, machado, doc.Id, marked.Id); got != "A revisar,Contexto" {
		t.Errorf("collections = %q, want them untouched by a refused change", got)
	}
	if left := decode[collectedBody](t, api.Patch(path, machado, map[string]any{"clear": []string{"collections"}})); len(left.Collections) != 0 {
		t.Errorf("collections = %+v, want none", left.Collections)
	}
	if got := collectionsOf(t, api, machado, doc.Id, marked.Id); got != "" {
		t.Errorf("collections = %q, want none saved", got)
	}

	expectStatus(t, api.Post(annotationsOf(doc.Id), machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{foreign.Id}})), http.StatusUnprocessableEntity)
	expectStatus(t, api.Post(annotationsOf(doc.Id), machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{uuid.NewString()}})), http.StatusUnprocessableEntity)
	collectedBookmark := bookmark("chapter-1", 0.1)
	collectedBookmark["collection_ids"] = []string{phrases.Id}
	expectStatus(t, api.Post(annotationsOf(doc.Id), machado, collectedBookmark), http.StatusUnprocessableEntity)
	saved := annotate(t, api, doc.Id, machado, bookmark("chapter-1", 0.3))
	expectStatus(t, api.Patch(annotationsOf(doc.Id)+"/"+saved.Id, machado, map[string]any{"collection_ids": []string{phrases.Id}}), http.StatusUnprocessableEntity)
}

func TestACollectionGathersPassagesOfEveryDocument(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	iliad := uploadEPUB(t, api, capitu, bookEPUB(t, "Ilíada", "Homero", "pt")).Id
	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "public"}), http.StatusOK)
	portrait := uploadEPUB(t, api, machado, bookEPUB(t, "Um retrato do artista quando jovem", "James Joyce", "pt")).Id
	phrases := createCollection(t, api, machado, "Frases", "#4a90c2")
	createCollection(t, api, machado, "Nova", "#d0021b")

	first := annotate(t, api, iliad, machado, highlight("chapter-1", 0, map[string]any{"collection_ids": []string{phrases.Id}, "body": "first"}))
	annotate(t, api, portrait, machado, highlight("chapter-3", 0.5, map[string]any{"collection_ids": []string{phrases.Id}, "body": "second"}))
	annotate(t, api, portrait, machado, highlight("chapter-3", 0.6, nil))

	gathered := decode[page[collectedBody]](t, api.Get(collectionsPath+"/"+phrases.Id+"/annotations", machado))
	if gathered.TotalCount != 2 || gathered.Items[0].Body != "second" || gathered.Items[1].Body != "first" {
		t.Fatalf("passages = %+v, want both, the last one put in first", gathered)
	}
	if book := gathered.Items[1].Document; book.Id != iliad || book.Manifestation == nil || book.Manifestation.Title != "Ilíada" || book.Manifestation.Authors[0].Name != "Homero" {
		t.Errorf("document = %+v, want the Iliad with its title and author", book)
	}
	if paged := decode[page[collectedBody]](t, api.Get(collectionsPath+"/"+phrases.Id+"/annotations?limit=1&offset=1", machado)); paged.TotalCount != 2 || len(paged.Items) != 1 || paged.Items[0].Body != "first" {
		t.Errorf("second page = %+v, want the first passage alone", paged)
	}

	if got := collectionNames(t, api, machado, "?sort=recent"); got != "Frases,Nova" {
		t.Errorf("collections = %q, want the last one used first", got)
	}
	later := createCollection(t, api, machado, "Depois", "#000000")
	expectStatus(t, api.Patch(annotationsOf(iliad)+"/"+first.Id, machado, map[string]any{"collection_ids": []string{phrases.Id, later.Id}}), http.StatusOK)
	if got := collectionNames(t, api, machado, "?sort=recent"); got != "Depois,Frases,Nova" {
		t.Errorf("collections = %q, want the one the old highlight was just put in first", got)
	}
	expectStatus(t, api.Delete(collectionsPath+"/"+later.Id, machado), http.StatusNoContent)
	if got := collectionNames(t, api, machado, "?document_id="+iliad); got != "Frases" {
		t.Errorf("collections in the Iliad = %q, want Frases", got)
	}

	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "private"}), http.StatusOK)
	if left := decode[page[collectedBody]](t, api.Get(collectionsPath+"/"+phrases.Id+"/annotations", machado)); left.TotalCount != 1 || left.Items[0].Body != "second" {
		t.Errorf("passages = %+v, want none of a document machado no longer sees", left)
	}
	if got := decode[collectionBody](t, api.Get(collectionsPath+"/"+phrases.Id, machado)); got.AnnotationCount != 1 {
		t.Errorf("count = %d, want 1", got.AnnotationCount)
	}
	if got := collectionNames(t, api, machado, "?document_id="+iliad); got != "" {
		t.Errorf("collections in a hidden document = %q, want none", got)
	}

	expectStatus(t, api.Delete(collectionsPath+"/"+phrases.Id, machado), http.StatusNoContent)
	if kept := decode[page[collectedBody]](t, api.Get(annotationsOf(portrait), machado)); kept.TotalCount != 2 || len(kept.Items[0].Collections) != 0 {
		t.Errorf("annotations = %+v, want both kept, in no collection", kept)
	}
}

func TestAnnotationCollectionEnumTagsMatchTheirValues(t *testing.T) {
	update, _ := reflect.TypeOf(UpdateAnnotationRequest{}).FieldByName("Body")
	collectionUpdate, _ := reflect.TypeOf(UpdateAnnotationCollectionRequest{}).FieldByName("Body")
	for _, tt := range []struct {
		of     reflect.Type
		field  string
		values []string
	}{
		{reflect.TypeOf(ListAnnotationCollectionsRequest{}), "Sort", appannotations.CollectionSort("").Values()},
		{reflect.TypeOf(ListAnnotationCollectionsRequest{}), "Scope", appannotations.CollectionScope("").Values()},
		{collectionUpdate.Type, "Scope", appannotations.CollectionScope("").Values()},
		{update.Type, "Clear", appannotations.Field("").Values()},
	} {
		field, _ := tt.of.FieldByName(tt.field)
		if got, want := field.Tag.Get("enum"), strings.Join(tt.values, ","); got != want {
			t.Errorf("%s.%s enum = %q, want %q", tt.of.Name(), tt.field, got, want)
		}
	}
}

func TestHighlightsMayOverlap(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)
	phrases := createCollection(t, api, machado, "Frases", "#4a90c2")
	review := createCollection(t, api, machado, "A revisar", "#d0021b")

	inside := highlight("chapter-1", 0.1, map[string]any{"body": "inside"})
	inside["target"].(map[string]any)["exact"] = "cigana oblíqua"
	inside["target"].(map[string]any)["cfi"] = "/4/2,/1:22,/1:36"
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"body": "first", "collection_ids": []string{phrases.Id}}))
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"body": "second", "collection_ids": []string{review.Id}}))
	annotate(t, api, doc.Id, machado, inside)

	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), machado))); !reflect.DeepEqual(got, []string{"first", "second", "inside"}) {
		t.Errorf("annotations = %q, want the passage in both collections and the part of it", got)
	}
}

type scopedCollectionBody struct {
	collectionBody
	Document *struct {
		Id            string
		Manifestation *struct{ Title string }
	}
	RemovedDocument *struct{ Title string } `json:"removed_document"`
}

func TestACollectionMayBelongToOneDocumentAlone(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	casmurro := uploadEPUB(t, api, machado, bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt")).Id
	iliad := uploadEPUB(t, api, capitu, bookEPUB(t, "Ilíada", "Homero", "pt")).Id
	phrases := createCollection(t, api, machado, "Frases", "#4a90c2")

	created := api.Post(collectionsPath, machado, map[string]any{"name": "Personagens", "color": "#d0021b", "document_id": casmurro})
	expectStatus(t, created, http.StatusCreated)
	characters := decode[scopedCollectionBody](t, created)
	if characters.Document == nil || characters.Document.Id != casmurro || characters.Document.Manifestation.Title != "Dom Casmurro" {
		t.Errorf("document = %+v, want Dom Casmurro", characters.Document)
	}
	if spanning := decode[scopedCollectionBody](t, api.Get(collectionsPath+"/"+phrases.Id, machado)); spanning.Document != nil || spanning.RemovedDocument != nil {
		t.Errorf("collection = %+v, want it to span every document", spanning)
	}

	expectStatus(t, api.Post(collectionsPath, machado, map[string]any{"name": "Personagens", "color": "#000000", "document_id": casmurro}), http.StatusConflict)
	createCollection(t, api, machado, "Personagens", "#000000")
	expectStatus(t, api.Post(collectionsPath, machado, map[string]any{"name": "Frases", "color": "#000000", "document_id": casmurro}), http.StatusCreated)
	expectStatus(t, api.Post(collectionsPath, machado, map[string]any{"name": "Hidden", "color": "#000000", "document_id": iliad}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Post(collectionsPath, machado, map[string]any{"name": "Nowhere", "color": "#000000", "document_id": uuid.NewString()}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(collectionsPath+"/"+characters.Id, machado, map[string]any{"name": "Frases"}), http.StatusConflict)

	if got := collectionNames(t, api, machado, "?usable_in="+casmurro); got != "Frases,Frases,Personagens,Personagens" {
		t.Errorf("collections usable in Dom Casmurro = %q, want those of every document and its own", got)
	}
	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "public"}), http.StatusOK)
	if got := collectionNames(t, api, machado, "?usable_in="+iliad); got != "Frases,Personagens" {
		t.Errorf("collections usable in the Iliad = %q, want only those of every document", got)
	}

	marked := annotate(t, api, casmurro, machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{characters.Id, phrases.Id}, "body": "Capitu"}))
	if got := collectionsOf(t, api, machado, casmurro, marked.Id); got != "Personagens,Frases" {
		t.Errorf("collections = %q, want Personagens and Frases", got)
	}
	expectStatus(t, api.Post(annotationsOf(iliad), machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{phrases.Id, characters.Id}})), http.StatusUnprocessableEntity)
	elsewhere := annotate(t, api, iliad, machado, highlight("chapter-1", 0.1, nil))
	expectStatus(t, api.Patch(annotationsOf(iliad)+"/"+elsewhere.Id, machado, map[string]any{"collection_ids": []string{characters.Id}}), http.StatusUnprocessableEntity)

	expectStatus(t, api.Patch("/documents/"+casmurro, machado, map[string]any{"visibility": "private"}), http.StatusOK)
	expectStatus(t, api.Post(collectionsPath, capitu, map[string]any{"name": "Dela", "color": "#000000", "document_id": casmurro}), http.StatusUnprocessableEntity)

	expectStatus(t, api.Delete("/documents/"+casmurro, machado), http.StatusNoContent)
	kept := decode[scopedCollectionBody](t, api.Get(collectionsPath+"/"+characters.Id, machado))
	if kept.Document != nil || kept.RemovedDocument == nil || kept.RemovedDocument.Title != "Dom Casmurro" || kept.AnnotationCount != 1 {
		t.Errorf("collection = %+v, want it kept on the removed Dom Casmurro, with its passage", kept)
	}
	if got := collectionNames(t, api, machado, "?usable_in="+iliad); got != "Frases,Personagens" {
		t.Errorf("collections usable in the Iliad = %q, want none of the removed document", got)
	}
}

func TestACollectionOfADocumentNoLongerSeenIsHidden(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	iliad := uploadEPUB(t, api, capitu, bookEPUB(t, "Ilíada", "Homero", "pt")).Id
	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "public"}), http.StatusOK)
	created := api.Post(collectionsPath, machado, map[string]any{"name": "Heróis", "color": "#d0021b", "document_id": iliad})
	expectStatus(t, created, http.StatusCreated)
	heroes := decode[collectionBody](t, created)

	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "private"}), http.StatusOK)
	if got := collectionNames(t, api, machado, ""); got != "" {
		t.Errorf("collections = %q, want none of a document machado no longer sees", got)
	}
	expectStatus(t, api.Get(collectionsPath+"/"+heroes.Id, machado), http.StatusNotFound)

	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "public"}), http.StatusOK)
	if got := collectionNames(t, api, machado, ""); got != "Heróis" {
		t.Errorf("collections = %q, want Heróis back", got)
	}
}

func TestAnEmptyCollectionOfARemovedDocumentStays(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	casmurro := uploadEPUB(t, api, machado, bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt")).Id
	created := api.Post(collectionsPath, machado, map[string]any{"name": "Personagens", "color": "#d0021b", "document_id": casmurro})
	expectStatus(t, created, http.StatusCreated)
	characters := decode[collectionBody](t, created)

	expectStatus(t, api.Delete("/documents/"+casmurro, machado), http.StatusNoContent)
	if kept := decode[scopedCollectionBody](t, api.Get(collectionsPath+"/"+characters.Id, machado)); kept.RemovedDocument == nil || kept.RemovedDocument.Title != "Dom Casmurro" {
		t.Errorf("collection = %+v, want it kept on the removed Dom Casmurro", kept)
	}
}

type narrowableBody struct {
	scopedCollectionBody
	NarrowableTo string `json:"narrowable_to"`
}

func TestACollectionIsWidenedAndNarrowed(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	casmurro := uploadEPUB(t, api, machado, bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt")).Id
	bras := uploadEPUB(t, api, machado, bookEPUB(t, "Memórias Póstumas de Brás Cubas", "Machado de Assis", "pt")).Id
	iliad := uploadEPUB(t, api, capitu, bookEPUB(t, "Ilíada", "Homero", "pt")).Id
	phrases := createCollection(t, api, machado, "Frases", "#4a90c2")
	path := collectionsPath + "/" + phrases.Id

	if got := decode[narrowableBody](t, api.Get(path, machado)); got.NarrowableTo != "" {
		t.Errorf("narrowable_to = %q, want none without a passage", got.NarrowableTo)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "one_document"}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "one_document", "document_id": iliad}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(path, machado, map[string]any{"document_id": casmurro}), http.StatusUnprocessableEntity)
	empty := decode[narrowableBody](t, api.Patch(path, machado, map[string]any{"scope": "one_document", "document_id": bras}))
	if empty.Document == nil || empty.Document.Id != bras {
		t.Errorf("document = %+v, want an empty collection narrowed to the document named", empty.Document)
	}
	widened := decode[narrowableBody](t, api.Patch(path, machado, map[string]any{"scope": "every_document"}))
	if widened.Document != nil {
		t.Errorf("document = %+v, want the collection widened to every document", widened.Document)
	}

	annotate(t, api, casmurro, machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{phrases.Id}}))
	if got := decode[narrowableBody](t, api.Get(path, machado)); got.NarrowableTo != casmurro {
		t.Errorf("narrowable_to = %q, want Dom Casmurro, where its passage is", got.NarrowableTo)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "one_document", "document_id": bras}), http.StatusUnprocessableEntity)
	narrowed := decode[narrowableBody](t, api.Patch(path, machado, map[string]any{"scope": "one_document", "name": "Frases de Capitu"}))
	if narrowed.Document == nil || narrowed.Document.Id != casmurro || narrowed.Name != "Frases de Capitu" || narrowed.NarrowableTo != "" {
		t.Errorf("collection = %+v, want it renamed and narrowed to Dom Casmurro", narrowed)
	}
	if again := decode[narrowableBody](t, api.Patch(path, machado, map[string]any{"scope": "one_document", "document_id": casmurro})); again.Document == nil || again.Document.Id != casmurro {
		t.Errorf("collection = %+v, want it left on Dom Casmurro", again)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "one_document", "document_id": bras}), http.StatusUnprocessableEntity)
	if got := collectionNames(t, api, machado, "?scope=one_document"); got != "Frases de Capitu" {
		t.Errorf("collections of one document = %q, want Frases de Capitu", got)
	}

	createCollection(t, api, machado, "Frases de Capitu", "#000000")
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "every_document"}), http.StatusConflict)
	if got := collectionNames(t, api, machado, "?scope=every_document"); got != "Frases de Capitu" {
		t.Errorf("collections of every document = %q, want only the new one, the other left on its book", got)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "every_document", "name": "Frases"}), http.StatusOK)

	annotate(t, api, bras, machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{phrases.Id}}))
	if got := decode[narrowableBody](t, api.Get(path, machado)); got.NarrowableTo != "" {
		t.Errorf("narrowable_to = %q, want none with passages in two documents", got.NarrowableTo)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "one_document"}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "sideways"}), http.StatusUnprocessableEntity)
	if got := collectionNames(t, api, machado, "?scope=every_document"); got != "Frases,Frases de Capitu" {
		t.Errorf("collections of every document = %q, want both", got)
	}
}

func TestACollectionWithAPassageOutOfReachStaysWide(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	casmurro := uploadEPUB(t, api, machado, bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt")).Id
	iliad := uploadEPUB(t, api, capitu, bookEPUB(t, "Ilíada", "Homero", "pt")).Id
	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "public"}), http.StatusOK)
	heroes := createCollection(t, api, machado, "Heróis", "#4a90c2")
	path := collectionsPath + "/" + heroes.Id
	annotate(t, api, iliad, machado, highlight("chapter-1", 0.1, map[string]any{"collection_ids": []string{heroes.Id}}))

	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "private"}), http.StatusOK)
	if got := decode[narrowableBody](t, api.Get(path, machado)); got.NarrowableTo != "" {
		t.Errorf("narrowable_to = %q, want none for a document machado no longer sees", got.NarrowableTo)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "one_document", "document_id": casmurro}), http.StatusUnprocessableEntity)

	expectStatus(t, api.Patch("/documents/"+iliad, capitu, map[string]any{"visibility": "public"}), http.StatusOK)
	expectStatus(t, api.Delete("/documents/"+iliad, capitu), http.StatusNoContent)
	if got := decode[narrowableBody](t, api.Get(path, machado)); got.NarrowableTo != "" {
		t.Errorf("narrowable_to = %q, want none for a removed document", got.NarrowableTo)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"scope": "one_document"}), http.StatusUnprocessableEntity)
}

func TestACollectionOfARemovedDocumentIsWidened(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	casmurro := uploadEPUB(t, api, machado, bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt")).Id
	created := api.Post(collectionsPath, machado, map[string]any{"name": "Personagens", "color": "#d0021b", "document_id": casmurro})
	expectStatus(t, created, http.StatusCreated)
	characters := decode[collectionBody](t, created)
	expectStatus(t, api.Delete("/documents/"+casmurro, machado), http.StatusNoContent)

	if got := collectionNames(t, api, machado, "?scope=one_document"); got != "Personagens" {
		t.Errorf("collections of one document = %q, want the one of the removed document", got)
	}
	widened := decode[scopedCollectionBody](t, api.Patch(collectionsPath+"/"+characters.Id, machado, map[string]any{"scope": "every_document"}))
	if widened.Document != nil || widened.RemovedDocument != nil {
		t.Errorf("collection = %+v, want it to span every document", widened)
	}
}

func TestNewCollectionsOfBookIsAUserSetting(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	if settings := decode[map[string]any](t, api.Get("/users/me/settings", machado)); settings["new_collections_of_book"] != false {
		t.Errorf("new_collections_of_book = %v, want false by default", settings["new_collections_of_book"])
	}
	if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"new_collections_of_book": true})); settings["new_collections_of_book"] != true {
		t.Errorf("new_collections_of_book = %v, want true once set", settings["new_collections_of_book"])
	}
	if settings := decode[map[string]any](t, api.Get("/users/me/settings", machado)); settings["new_collections_of_book"] != true {
		t.Errorf("new_collections_of_book = %v, want it saved", settings["new_collections_of_book"])
	}
}
