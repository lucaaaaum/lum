package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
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
	if err := run(context.Background(), os.Getenv, os.ReadFile); err != nil {
		log.Fatal(err)
	}
}

// run serves the API and runs the job queue until ctx ends or the process
// receives SIGINT or SIGTERM, then lets open requests and running jobs finish.
func run(ctx context.Context, getenv func(string) string, readFile func(string) ([]byte, error)) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("Starting lum...", "version", buildVersion())

	cfg, err := config.Load(getenv, readFile)
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}
	log.SetLevel(cfg.LogLevel)
	if cfg.File != "" {
		log.Info("Read the configuration file", "path", cfg.File)
	}

	log.Info("Migrating the database...", "path", cfg.DBPath)
	if err := database.Migrate(cfg.DBPath); err != nil {
		return fmt.Errorf("failed to migrate the database: %w", err)
	}
	if err := database.MigrateJobs(ctx, cfg.DBPath); err != nil {
		return fmt.Errorf("failed to migrate the job queue: %w", err)
	}

	log.Info("Opening database connection...", "path", cfg.DBPath)
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open the database: %w", err)
	}
	defer db.Close()

	log.Info("Bootstrapping Huma API server...")
	mux := http.NewServeMux()

	jwtService, err := jwt.NewJwtService(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		return fmt.Errorf("failed to create the JWT service: %w", err)
	}
	apiConfig := huma.DefaultConfig("lum", buildVersion())
	apiConfig.Components.SecuritySchemes = handlers.SecuritySchemes()
	api := humago.New(mux, apiConfig)
	api.UseMiddleware(handlers.Authenticate(api, jwtService))

	argonService := argon.NewArgonHashService()

	filesystemStorageService, err := filesystem.NewFilesystemStorageService(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("failed to open the data directory: %w", err)
	}
	defer filesystemStorageService.Close()

	unitOfWorkManager := uow.NewManager(db)
	sources := metadataSources(cfg.MetadataSources)
	library := documents.LibrarySettings{Layout: cfg.LibraryLayout, Template: cfg.LibraryTemplate}
	log.Info("Starting the job queue...", "metadata_sources", cfg.MetadataSources, "library_layout", library.Layout, "library_template", library.Template)
	jobsPool, err := database.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open the job queue's database connection: %w", err)
	}
	defer jobsPool.Close()
	jobs, err := startJobs(ctx, jobsPool, unitOfWorkManager, sources, filesystemStorageService, library)
	if err != nil {
		return err
	}
	var enqueueLookup func(context.Context, uuid.UUID) error
	if len(sources) > 0 {
		inserter, err := river.NewClient(riversqlite.New(db), &river.Config{})
		if err != nil {
			return errors.Join(fmt.Errorf("failed to create the job inserter: %w", err), stopJobs(jobs))
		}
		enqueueLookup = workers.EnqueueMetadataLookup(inserter)
	}
	if library.Layout != documents.LibraryFlat {
		if _, err := jobs.Insert(ctx, workers.LibraryArrangementArgs{}, nil); err != nil {
			return errors.Join(fmt.Errorf("failed to schedule the library arrangement: %w", err), stopJobs(jobs))
		}
	}

	log.Info("Setting up the handlers...")
	handlers.NewUsersHandler(unitOfWorkManager, argonService, cfg.UserVisibility).MapEndpoints(api)
	handlers.NewAuthHandler(unitOfWorkManager, argonService, jwtService, cfg.Registration).MapEndpoints(api)
	handlers.NewDocumentsHandler(unitOfWorkManager, filesystemStorageService, cfg.MaxUploadSize, cfg.DocumentDownload, library, enqueueLookup).MapEndpoints(api)
	handlers.NewCatalogHandler(unitOfWorkManager).MapEndpoints(api)

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("failed to listen on %s: %w", cfg.Addr, err), stopJobs(jobs))
	}
	server := &http.Server{Handler: mux}
	served := make(chan error, 1)
	go func() {
		served <- server.Serve(listener)
	}()
	log.Info("Started the server", "addr", listener.Addr())

	select {
	case <-ctx.Done():
		log.Info("Stopping lum...")
		return shutdown(server, jobs)
	case err := <-served:
		return errors.Join(fmt.Errorf("the server stopped: %w", err), stopJobs(jobs))
	}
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
// enabled, the metadata lookups. River runs on a pool of its own with a single
// connection, as its SQLite driver advises: River's internal work runs in
// parallel, which SQLite only serializes, and the API's pool keeps serving
// requests meanwhile. The jobs outlive ctx, so that stopping lum lets the
// running ones finish instead of cancelling them.
func startJobs(ctx context.Context, pool *sql.DB, unitOfWorkManager *uow.Manager, sources []documents.MetadataSource, storage documents.StorageService, library documents.LibrarySettings) (*river.Client[*sql.Tx], error) {
	pool.SetMaxOpenConns(1)

	riverWorkers := river.NewWorkers()
	queues := map[string]river.QueueConfig{
		workers.QueueLibrary: {MaxWorkers: 1},
	}
	if err := river.AddWorkerSafely(riverWorkers, workers.NewLibraryArrangementWorker(unitOfWorkManager, storage, library)); err != nil {
		return nil, fmt.Errorf("failed to register the library arrangement worker: %w", err)
	}
	if len(sources) > 0 {
		if err := river.AddWorkerSafely(riverWorkers, workers.NewMetadataLookupWorker(unitOfWorkManager, sources, storage, library)); err != nil {
			return nil, fmt.Errorf("failed to register the metadata lookup worker: %w", err)
		}
		queues[workers.QueueMetadata] = river.QueueConfig{MaxWorkers: 1}
	}
	client, err := river.NewClient(riversqlite.New(pool), &river.Config{
		Queues:          queues,
		Workers:         riverWorkers,
		SoftStopTimeout: jobSoftStopTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create the job queue: %w", err)
	}
	if err := client.Start(context.WithoutCancel(ctx)); err != nil {
		return nil, fmt.Errorf("failed to start the job queue: %w", err)
	}
	return client, nil
}

func stopJobs(jobs *river.Client[*sql.Tx]) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := jobs.Stop(ctx); err != nil {
		return fmt.Errorf("failed to stop the job queue: %w", err)
	}
	return nil
}

// shutdown stops taking requests and jobs and lets the running ones finish;
// a second signal kills the process at once.
func shutdown(server *http.Server, jobs *river.Client[*sql.Tx]) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	var errs []error
	if err := server.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("failed to stop the server: %w", err))
	}
	if err := jobs.Stop(ctx); err != nil {
		errs = append(errs, fmt.Errorf("failed to stop the job queue: %w", err))
	}
	return errors.Join(errs...)
}
