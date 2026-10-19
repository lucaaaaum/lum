package main

import (
	"context"
	"net/http"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type helloOutput struct {
	ContentType string `header:"Content-Type"`
	Body        []byte
}

func NewHelloOutput() *helloOutput {
	return &helloOutput{
		ContentType: "text/plain",
		Body:        []byte("Hello, World!"),
	}
}

func main() {
	log.Info("Bootstrapping Huma API server...")
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("lum", "0.1.0"))

	log.Info("Setting up the handlers...")
	huma.Get(api, "/hello", func(ctx context.Context, _ *struct{}) (*helloOutput, error) {
		return NewHelloOutput(), nil
	})

	log.Info("Starting the server on port 8080...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
