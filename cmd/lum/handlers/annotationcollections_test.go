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
	Collection *collectionBody
	Document   struct {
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

func collectionOf(t *testing.T, api humatest.TestAPI, user, documentId, annotationId string) *collectionBody {
	t.Helper()
	for _, item := range decode[page[collectedBody]](t, api.Get(annotationsOf(documentId), user)).Items {
		if item.Id == annotationId {
			return item.Collection
		}
	}
	t.Fatalf("annotation %s is not listed", annotationId)
	return nil
}

func TestHighlightsGoInTheirUsersCollections(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := upload(t, api, machado, map[string]string{"visibility": "public"})
	phrases := createCollection(t, api, machado, "Frases", "#4a90c2")
	review := createCollection(t, api, machado, "A revisar", "#d0021b")
	foreign := createCollection(t, api, capitu, "De Capitu", "#000000")

	marked := annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"collection_id": phrases.Id, "visibility": "public", "body": "phrase"}))
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.2, map[string]any{"body": "loose"}))
	path := annotationsOf(doc.Id) + "/" + marked.Id

	if got := collectionOf(t, api, machado, doc.Id, marked.Id); got == nil || got.Name != "Frases" || got.Color != "#4a90c2" {
		t.Errorf("collection = %+v, want its name and color", got)
	}
	if got := collectionOf(t, api, capitu, doc.Id, marked.Id); got != nil {
		t.Errorf("capitu sees the collection %+v, want it kept from her", got)
	}
	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id)+"?collection_id="+phrases.Id+"&collection_id="+review.Id, machado))); !reflect.DeepEqual(got, []string{"phrase"}) {
		t.Errorf("annotations in the collections = %q, want the one in Frases", got)
	}
	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id)+"?collection_id="+phrases.Id, capitu))); len(got) != 0 {
		t.Errorf("capitu finds %q by machado's collection, want nothing", got)
	}

	kept := decode[collectedBody](t, api.Patch(path, machado, map[string]any{"body": "note"}))
	if kept.Collection == nil || kept.Collection.Id != phrases.Id {
		t.Errorf("collection = %+v, want it kept when only the note changes", kept.Collection)
	}
	moved := decode[collectedBody](t, api.Patch(path, machado, map[string]any{"collection_id": review.Id}))
	if moved.Collection == nil || moved.Collection.Id != review.Id {
		t.Errorf("collection = %+v, want A revisar", moved.Collection)
	}
	expectStatus(t, api.Patch(path, machado, map[string]any{"collection_id": phrases.Id, "clear": []string{"collection"}}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(path, machado, map[string]any{"collection_id": foreign.Id}), http.StatusUnprocessableEntity)
	if left := decode[collectedBody](t, api.Patch(path, machado, map[string]any{"clear": []string{"collection"}})); left.Collection != nil {
		t.Errorf("collection = %+v, want none", left.Collection)
	}
	if got := collectionOf(t, api, machado, doc.Id, marked.Id); got != nil {
		t.Errorf("collection = %+v, want none saved", got)
	}

	expectStatus(t, api.Post(annotationsOf(doc.Id), machado, highlight("chapter-1", 0.1, map[string]any{"collection_id": foreign.Id})), http.StatusUnprocessableEntity)
	expectStatus(t, api.Post(annotationsOf(doc.Id), machado, highlight("chapter-1", 0.1, map[string]any{"collection_id": uuid.NewString()})), http.StatusUnprocessableEntity)
	collectedBookmark := bookmark("chapter-1", 0.1)
	collectedBookmark["collection_id"] = phrases.Id
	expectStatus(t, api.Post(annotationsOf(doc.Id), machado, collectedBookmark), http.StatusUnprocessableEntity)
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

	annotate(t, api, iliad, machado, highlight("chapter-1", 0, map[string]any{"collection_id": phrases.Id, "body": "first"}))
	annotate(t, api, portrait, machado, highlight("chapter-3", 0.5, map[string]any{"collection_id": phrases.Id, "body": "second"}))
	annotate(t, api, portrait, machado, highlight("chapter-3", 0.6, nil))

	gathered := decode[page[collectedBody]](t, api.Get(collectionsPath+"/"+phrases.Id+"/annotations", machado))
	if gathered.TotalCount != 2 || gathered.Items[0].Body != "second" || gathered.Items[1].Body != "first" {
		t.Fatalf("passages = %+v, want both, the last one made first", gathered)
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
	if kept := decode[page[collectedBody]](t, api.Get(annotationsOf(portrait), machado)); kept.TotalCount != 2 || kept.Items[0].Collection != nil {
		t.Errorf("annotations = %+v, want both kept, in no collection", kept)
	}
}

func TestAnnotationCollectionEnumTagsMatchTheirValues(t *testing.T) {
	update, _ := reflect.TypeOf(UpdateAnnotationRequest{}).FieldByName("Body")
	for _, tt := range []struct {
		of     reflect.Type
		field  string
		values []string
	}{
		{reflect.TypeOf(ListAnnotationCollectionsRequest{}), "Sort", appannotations.CollectionSort("").Values()},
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
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"body": "first", "collection_id": phrases.Id}))
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"body": "second", "collection_id": review.Id}))
	annotate(t, api, doc.Id, machado, inside)

	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), machado))); !reflect.DeepEqual(got, []string{"first", "second", "inside"}) {
		t.Errorf("annotations = %q, want the passage in both collections and the part of it", got)
	}
}
