package handlers

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"lum/internal/domain/auth"
)

// APIPrefix holds every operation, its OpenAPI document and its docs, leaving
// the other paths to the interface. Its version lets a client installed long
// ago tell whether a server still speaks its API.
const APIPrefix = "/api/v1"

// NewAPI serves lum's API on mux, under APIPrefix, and returns where handlers
// map their endpoints. The OpenAPI document names APIPrefix as its server,
// so its paths, operation ids and summaries stay free of it.
func NewAPI(mux *http.ServeMux, version string, tokens auth.TokenService) huma.API {
	config := huma.DefaultConfig("lum", version)
	config.Servers = []*huma.Server{{URL: APIPrefix}}
	config.Components.SecuritySchemes = securitySchemes()
	operations := http.NewServeMux()
	operations.HandleFunc("/", noOperation)
	api := humago.New(operations, config)
	api.UseMiddleware(authenticate(api, tokens))
	mux.Handle(APIPrefix+"/", http.StripPrefix(APIPrefix, operations))
	return api
}

func noOperation(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"title":"Not Found","status":404,"detail":"No operation answers at this path"}`))
}
