package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riversqlite"

	"lum/cmd/lum/handlers"
	"lum/cmd/lum/workers"
	_ "lum/ent/runtime"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
	"lum/internal/infra/auth/jwt"
	"lum/internal/infra/config"
	"lum/internal/infra/database"
	"lum/internal/infra/documents/filesystem"
	"lum/internal/infra/documents/openlibrary"
	"lum/internal/infra/hashing/argon"
)

const (
	// shutdownTimeout bounds how long open requests and running jobs get to
	// finish once lum is asked to stop.
	shutdownTimeout = 30 * time.Second
	// jobSoftStopTimeout leaves running jobs part of it before their contexts
	// are cancelled; River retries them on the next start.
	jobSoftStopTimeout = 20 * time.Second
	// sourceTimeout bounds each request to an external metadata source.
	sourceTimeout = 15 * time.Second
)

func main() {
	log.Info("Starting lum...", "version", buildVersion())

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Invalid configuration:\n%v", err)
	}
	log.SetLevel(cfg.LogLevel)
	if cfg.File != "" {
		log.Info("Read the configuration file", "path", cfg.File)
	}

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

	jwtService, err := jwt.NewJwtService(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		log.Fatalf("Failed to create JWT service: %v", err)
	}
	apiConfig := huma.DefaultConfig("lum", buildVersion())
	apiConfig.Components.SecuritySchemes = handlers.SecuritySchemes()
	api := humago.New(mux, apiConfig)
	api.UseMiddleware(handlers.Authenticate(api, jwtService))

	argonService := argon.NewArgonHashService()

	filesystemStorageService, err := filesystem.NewFilesystemStorageService(cfg.DataDir)
	if err != nil {
		log.Fatalf("Failed to open data directory: %v", err)
	}
	defer filesystemStorageService.Close()

	unitOfWorkManager := uow.NewManager(db)
	sources := metadataSources(cfg.MetadataSources)
	library := documents.LibrarySettings{Layout: cfg.LibraryLayout, Template: cfg.LibraryTemplate}
	log.Info("Starting the job queue...", "metadata_sources", cfg.MetadataSources, "library_layout", library.Layout, "library_template", library.Template)
	jobs := startJobs(cfg.DBPath, unitOfWorkManager, sources, filesystemStorageService, library)
	var enqueueLookup func(context.Context, uuid.UUID) error
	if len(sources) > 0 {
		enqueueLookup = workers.EnqueueMetadataLookup(jobInserter(db))
	}
	if library.Layout != documents.LibraryFlat {
		if _, err := jobs.Insert(context.Background(), workers.LibraryArrangementArgs{}, nil); err != nil {
			log.Fatalf("Failed to schedule the library arrangement: %v", err)
		}
	}

	log.Info("Setting up the handlers...")
	handlers.NewUsersHandler(unitOfWorkManager, argonService, cfg.UserVisibility).MapEndpoints(api)
	handlers.NewAuthHandler(unitOfWorkManager, argonService, jwtService, cfg.Registration).MapEndpoints(api)
	handlers.NewDocumentsHandler(unitOfWorkManager, filesystemStorageService, cfg.MaxUploadSize, cfg.DocumentDownload, library, enqueueLookup).MapEndpoints(api)
	handlers.NewCatalogHandler(unitOfWorkManager).MapEndpoints(api)

	server := &http.Server{Addr: cfg.Addr, Handler: mux}
	go func() {
		log.Info("Starting the server...", "addr", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	waitForStop()
	shutdown(server, jobs)
}

func metadataSources(names []string) []documents.MetadataSource {
	var sources []documents.MetadataSource
	for _, name := range names {
		switch name {
		case config.MetadataSourceOpenLibrary:
			sources = append(sources, openlibrary.New("https://openlibrary.org", &http.Client{Timeout: sourceTimeout}, "lum/"+buildVersion()))
		}
	}
	return sources
}

// startJobs runs the library arrangement and, when a metadata source is
// enabled, the metadata lookups. River runs on a pool of its own with a single connection, as its
// SQLite driver advises: River's internal work runs in parallel, which SQLite
// only serializes, and the API's pool keeps serving requests meanwhile.
func startJobs(dbPath string, unitOfWorkManager *uow.Manager, sources []documents.MetadataSource, storage documents.StorageService, library documents.LibrarySettings) *river.Client[*sql.Tx] {
	pool, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open the job queue's database connection: %v", err)
	}
	pool.SetMaxOpenConns(1)

	riverWorkers := river.NewWorkers()
	queues := map[string]river.QueueConfig{
		workers.QueueLibrary: {MaxWorkers: 1},
	}
	if err := river.AddWorkerSafely(riverWorkers, workers.NewLibraryArrangementWorker(unitOfWorkManager, storage, library)); err != nil {
		log.Fatalf("Failed to register the library arrangement worker: %v", err)
	}
	if len(sources) > 0 {
		if err := river.AddWorkerSafely(riverWorkers, workers.NewMetadataLookupWorker(unitOfWorkManager, sources, storage, library)); err != nil {
			log.Fatalf("Failed to register the metadata lookup worker: %v", err)
		}
		queues[workers.QueueMetadata] = river.QueueConfig{MaxWorkers: 1}
	}
	client, err := river.NewClient(riversqlite.New(pool), &river.Config{
		Queues:          queues,
		Workers:         riverWorkers,
		SoftStopTimeout: jobSoftStopTimeout,
	})
	if err != nil {
		log.Fatalf("Failed to create the job queue: %v", err)
	}
	if err := client.Start(context.Background()); err != nil {
		log.Fatalf("Failed to start the job queue: %v", err)
	}
	return client
}

// jobInserter only inserts jobs, on the API's own pool, so that a job joins
// the transaction of the unit of work that enqueues it.
func jobInserter(db *sql.DB) *river.Client[*sql.Tx] {
	inserter, err := river.NewClient(riversqlite.New(db), &river.Config{})
	if err != nil {
		log.Fatalf("Failed to create the job inserter: %v", err)
	}
	return inserter
}

func waitForStop() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
}

// shutdown stops taking requests and jobs and lets the running ones finish;
// a second signal kills the process at once.
func shutdown(server *http.Server, jobs *river.Client[*sql.Tx]) {
	log.Info("Stopping lum...")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Error("Failed to stop the server", "error", err)
	}
	if err := jobs.Stop(ctx); err != nil {
		log.Error("Failed to stop the job queue", "error", err)
	}
}
