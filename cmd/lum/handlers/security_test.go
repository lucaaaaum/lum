package handlers

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"
	"time"

	"lum/internal/domain/auth"
	"lum/internal/infra/auth/jwt"
)

func TestEveryOperationRefusesADeletedAccount(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	tokens, err := jwt.NewJwtService(testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.GenerateToken("01a1551e-be8f-7d54-a1d9-deb9472d1f84")
	if err != nil {
		t.Fatal(err)
	}
	header := "Authorization: Bearer " + token
	const id = "01a1551e-be8f-7d54-a1d9-deb9472d1f85"

	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	file, err := writer.CreateFormFile("file", "dom-casmurro.pdf")
	if err != nil {
		t.Fatal(err)
	}
	file.Write([]byte("%PDF-1.7\n"))
	writer.Close()

	for _, path := range []string{
		"/users", "/users/me", "/users/me/settings", "/users/" + id,
		"/documents", "/documents/" + id, "/documents/" + id + "/file/download",
		"/manifestations", "/manifestations/" + id,
		"/works", "/works/" + id, "/works/" + id + "/expressions",
		"/expressions", "/expressions/" + id,
		"/agents", "/agents/" + id, "/agents/" + id + "/names", "/agents/" + id + "/relations",
		"/system/settings", "/system/settings/public",
	} {
		expectStatus(t, api.Get(path, header), http.StatusUnauthorized)
	}
	expectStatus(t, api.Post("/users", header, map[string]any{"username": "capitu", "password": testPassword}), http.StatusUnauthorized)
	expectStatus(t, api.Patch("/users/me/settings", header, map[string]any{"profile_visibility": "public"}), http.StatusUnauthorized)
	expectStatus(t, api.Patch("/documents/"+id, header, map[string]any{"description": "Capitu's copy"}), http.StatusUnauthorized)
	expectStatus(t, api.Post("/documents", header, "Content-Type: "+writer.FormDataContentType(), &form), http.StatusUnauthorized)
}
