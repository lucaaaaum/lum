package main

import (
	"context"
	"net/http"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"lum/cmd/lum/handlers"
	_ "lum/ent/runtime"
	"lum/internal/application/uow"
	"lum/internal/infra/auth/jwt"
	"lum/internal/infra/config"
	"lum/internal/infra/database"
	"lum/internal/infra/documents/filesystem"
	"lum/internal/infra/hashing/argon"
)

func main() {
	log.Info("Starting lum...", "version", buildVersion())

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Invalid configuration:\n%v", err)
	}
	log.SetLevel(cfg.LogLevel)

	log.Info("Migrating the database...", "path", cfg.DBPath)
	if err := database.Migrate(cfg.DBPath); err != nil {
		log.Fatalf("Failed to migrate the database: %v", err)
	}
	if err := database.MigrateJobs(context.Background(), cfg.DBPath); err != nil {
		log.Fatalf("Failed to migrate the job queue: %v", err)
	}

	log.Info("Opening database connection...", "path", cfg.DBPath)
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	log.Info("Bootstrapping Huma API server...")
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("lum", buildVersion()))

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
	unitOfWorkManager := uow.NewManager(db)
	handlers.NewUsersHandler(unitOfWorkManager).MapEndpoints(api)
	handlers.NewAuthHandler(unitOfWorkManager, argonService, jwtService).MapEndpoints(api)
	handlers.NewDocumentsHandler(unitOfWorkManager, filesystemStorageService, cfg.MaxUploadSize).MapEndpoints(api)

	log.Info("Starting the server...", "addr", cfg.Addr)
	err = http.ListenAndServe(cfg.Addr, mux)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
