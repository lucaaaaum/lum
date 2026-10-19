package main

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"charm.land/log/v2"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	_ "modernc.org/sqlite"

	"lum/cmd/lum/handlers"
	"lum/ent"
	_ "lum/ent/runtime"
	"lum/internal/infra/auth/jwt"
	"lum/internal/infra/hashing/argon"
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
	log.Info("Starting lum...")

	log.Info("Opening database connection...")
	db, err := sql.Open("sqlite", "file:lum.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	defer client.Close()

	log.Info("Creating database schema...")
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("Failed to create schema: %v", err)
	}

	log.Info("Bootstrapping Huma API server...")
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("lum", "0.1.0"))

	jwtService, err := jwt.NewJwtService("shhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh it's a secret", time.Hour*24)
	if err != nil {
		log.Fatalf("Failed to create JWT service: %v", err)
	}
	argonService := argon.NewArgonHashService()

	log.Info("Setting up the handlers...")
	handlers.NewUsersHandler(client).MapEndpoints(api)
	handlers.NewAuthHandler(client, argonService, jwtService).MapEndpoints(api)

	log.Info("Starting the server on port 8080...")
	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
