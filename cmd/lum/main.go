package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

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
	"lum/internal/infra/config"
	"lum/internal/infra/documents/filesystem"
	"lum/internal/infra/hashing/argon"
)

func main() {
	log.Info("Starting lum...")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Invalid configuration:\n%v", err)
	}
	log.SetLevel(cfg.LogLevel)

	log.Info("Opening database connection...", "path", cfg.DBPath)
	// Foreign keys are not configurable: the OnDelete rules depend on them.
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", cfg.DBPath))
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

	jwtService, err := jwt.NewJwtService(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		log.Fatalf("Failed to create JWT service: %v", err)
	}
	argonService := argon.NewArgonHashService()

	filesystemStorageService, err := filesystem.NewFilesystemStorageService(cfg.DataDir)
	if err != nil {
		log.Fatalf("Failed to open data directory: %v", err)
	}
	defer filesystemStorageService.Close()

	log.Info("Setting up the handlers...")
	handlers.NewUsersHandler(client).MapEndpoints(api)
	handlers.NewAuthHandler(client, argonService, jwtService).MapEndpoints(api)
	handlers.NewDocumentsHandler(client, filesystemStorageService).MapEndpoints(api)

	log.Info("Starting the server...", "addr", cfg.Addr)
	err = http.ListenAndServe(cfg.Addr, mux)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
