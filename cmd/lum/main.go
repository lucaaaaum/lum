package main

import (
	"context"
	"net/http"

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
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("lum", "0.1.0"))
	huma.Get(api, "/hello", func(ctx context.Context, _ *struct{}) (*helloOutput, error) {
		return NewHelloOutput(), nil
	})
	http.ListenAndServe(":8080", mux)
}
