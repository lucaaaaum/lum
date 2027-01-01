package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"charm.land/log/v2"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riversqlite"

	"lum/cmd/lum/handlers"
	"lum/cmd/lum/workers"
	_ "lum/ent/runtime"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/infra/auth/jwt"
	"lum/internal/infra/catalog/wikimedia"
	"lum/internal/infra/config"
	"lum/internal/infra/database"
	"lum/internal/infra/documents/epub"
	"lum/internal/infra/documents/filesystem"
	"lum/internal/infra/documents/images"
	"lum/internal/infra/documents/openlibrary"
	"lum/internal/infra/documents/pdf"
	"lum/internal/infra/hashing/argon"
	"lum/web"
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
	if err := run(context.Background(), os.Getenv, os.ReadFile, os.Stdin); err != nil {
		log.Fatal(err)
	}
}

// run serves the API and runs the job queue until ctx ends or the process
// receives SIGINT or SIGTERM, or, in local mode, until stdin ends, then lets open requests and running jobs finish.
func run(ctx context.Context, getenv func(string) string, readFile func(string) ([]byte, error), stdin io.Reader) error {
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

	if cfg.LocalSecret != "" {
		go stopWithParent(stdin, stop)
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
	api := handlers.NewAPI(mux, buildVersion(), jwtService)
	mux.Handle("/", handlers.Interface(web.Files()))

	argonService := argon.NewArgonHashService()

	filesystemStorageService, err := filesystem.NewFilesystemStorageService(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("failed to open the data directory: %w", err)
	}
	defer filesystemStorageService.Close()

	unitOfWorkManager := uow.NewManager(db)
	configured := configuredSettings(cfg)
	var settings system.Settings
	err = unitOfWorkManager.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		settings, err = system.Current(ctx, client, configured)
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to read the system settings: %w", err)
	}

	log.Info("Starting the job queue...", "metadata_sources", settings.MetadataSources, "agent_sources", settings.AgentSources, "library_layout", settings.Library.Layout, "library_template", settings.Library.Template)
	jobsPool, err := database.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open the job queue's database connection: %w", err)
	}
	defer jobsPool.Close()
	jobs, err := startJobs(ctx, jobsPool, unitOfWorkManager, metadataSources(), agentSources(), filesystemStorageService, publicationFormats(), configured)
	if err != nil {
		return err
	}
	inserter, err := river.NewClient(riversqlite.New(db), &river.Config{})
	if err != nil {
		return errors.Join(fmt.Errorf("failed to create the job inserter: %w", err), stopJobs(jobs))
	}
	if settings.Library.Layout != documents.LibraryFlat {
		if _, err := jobs.Insert(ctx, workers.ArrangementOf(settings.Library), nil); err != nil {
			return errors.Join(fmt.Errorf("failed to schedule the library arrangement: %w", err), stopJobs(jobs))
		}
	}

	if _, err := jobs.Insert(ctx, workers.PageCountArgs{}, nil); err != nil {
		return errors.Join(fmt.Errorf("failed to schedule the page count: %w", err), stopJobs(jobs))
	}

	log.Info("Setting up the handlers...")
	handlers.NewUsersHandler(unitOfWorkManager, argonService, configured).MapEndpoints(api)
	handlers.NewAuthHandler(unitOfWorkManager, argonService, jwtService, configured, cfg.LocalSecret).MapEndpoints(api)
	handlers.NewInvitationsHandler(unitOfWorkManager, configured).MapEndpoints(api)
	handlers.NewPersonalTokensHandler(unitOfWorkManager).MapEndpoints(api)
	documentsHandler := handlers.NewDocumentsHandler(unitOfWorkManager, filesystemStorageService, publicationFormats(), images.NewScaler(), publicationFinders(), cfg.MaxUploadSize, configured, workers.EnqueueMetadataLookup(inserter), workers.EnqueuePageCount(inserter))
	documentsHandler.MapEndpoints(api)
	handlers.NewCatalogHandler(unitOfWorkManager, configured, workers.EnqueueAgentProfileLookup(inserter)).MapEndpoints(api)
	handlers.NewReaderProfilesHandler(unitOfWorkManager, configured).MapEndpoints(api)
	shelvesHandler := handlers.NewShelvesHandler(unitOfWorkManager, configured)
	shelvesHandler.MapEndpoints(api)
	readingsHandler := handlers.NewReadingsHandler(unitOfWorkManager, configured)
	readingsHandler.MapEndpoints(api)
	annotationsHandler := handlers.NewAnnotationsHandler(unitOfWorkManager, configured)
	annotationsHandler.MapEndpoints(api)
	handlers.NewAnnotationCollectionsHandler(unitOfWorkManager).MapEndpoints(api)
	handlers.NewAnnotationExportHandler(unitOfWorkManager, filesystemStorageService, publicationFormats(), buildVersion(), time.Now).MapEndpoints(api)
	handlers.NewSystemHandler(unitOfWorkManager, configured, workers.EnqueueLibraryArrangement(inserter)).MapEndpoints(api)
	handlers.NewServerHandler(unitOfWorkManager, buildVersion(), configured, cfg.LocalSecret != "").MapEndpoints(api)
	handlers.NewMCPHandler(unitOfWorkManager, buildVersion(), documentsHandler, shelvesHandler, readingsHandler, annotationsHandler).Map(mux)

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("failed to listen on %s: %w", cfg.Addr, err), stopJobs(jobs))
	}
	server := &http.Server{Handler: handlers.Compressed(mux)}
	if cfg.LocalSecret != "" {
		server.Handler = handlers.OnlyFromThisComputer(mux)
	}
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

// stopWithParent ends lum with the program that started it in local mode,
// even one that crashed: the pipe it held to lum's stdin closes with it.
func stopWithParent(stdin io.Reader, stop func()) {
	io.Copy(io.Discard, stdin)
	stop()
}

// configuredSettings is what the defaults, the configuration file and the
// environment give the settings the administrator may change, locking those
// the file or the environment set.
func configuredSettings(cfg config.Config) system.Configured {
	locked := map[system.Key]bool{}
	for _, key := range system.Keys {
		locked[key] = cfg.Given[string(key)]
	}
	return system.Configured{
		Settings: system.Settings{
			InstanceName:           cfg.InstanceName,
			Registration:           cfg.Registration,
			UserVisibility:         cfg.UserVisibility,
			DocumentDownload:       cfg.DocumentDownload,
			DocumentIdentification: cfg.DocumentIdentification,
			ReadingVisibility:      cfg.ReadingVisibility,
			AnnotationVisibility:   cfg.AnnotationVisibility,
			Library:                documents.LibrarySettings{Layout: cfg.LibraryLayout, Template: cfg.LibraryTemplate},
			MetadataSources:        cfg.MetadataSources,
			AgentSources:           cfg.AgentSources,
			ReaderFetch:            cfg.ReaderFetch,
		},
		Locked: locked,
	}
}

// publicationFormats lists, by media type, the formats lum's reader shows.
func publicationFormats() map[string]documents.PublicationFormat {
	return map[string]documents.PublicationFormat{
		"application/epub+zip": epub.NewFormat(),
		"application/pdf":      pdf.NewFormat(),
	}
}

// metadataSources builds every source lum knows; the settings in force pick
// which ones a lookup asks.
func metadataSources() map[documents.MetadataSourceName]documents.MetadataSource {
	return map[documents.MetadataSourceName]documents.MetadataSource{
		documents.MetadataSourceOpenLibrary: openlibrary.New("https://openlibrary.org", &http.Client{Timeout: sourceTimeout}, "lum/"+buildVersion()),
	}
}

// publicationFinders builds the sources a person may search to identify a
// document; the settings in force pick which ones they may ask.
func publicationFinders() map[documents.MetadataSourceName]documents.PublicationFinder {
	return map[documents.MetadataSourceName]documents.PublicationFinder{
		documents.MetadataSourceOpenLibrary: openlibrary.New("https://openlibrary.org", &http.Client{Timeout: sourceTimeout}, "lum/"+buildVersion()),
	}
}

// agentSources builds every source of agents' profiles lum knows; the
// settings in force pick which ones a lookup asks.
func agentSources() map[catalog.AgentSourceName]catalog.AgentSource {
	return map[catalog.AgentSourceName]catalog.AgentSource{
		catalog.AgentSourceOpenLibrary: openlibrary.New("https://openlibrary.org", &http.Client{Timeout: sourceTimeout}, userAgent()),
		catalog.AgentSourceWikimedia:   wikimedia.New(wikimedia.DefaultEndpoints(), &http.Client{Timeout: sourceTimeout}, userAgent()),
	}
}

// userAgent identifies lum to the sources it asks, as Wikimedia's policy
// asks, with where to learn what it is.
func userAgent() string {
	return "lum/" + buildVersion() + " (https://github.com/lucaaaaum/lum)"
}

// profileLanguages are the languages whose biographies and quotes lum keeps:
// those the interface is translated to.
var profileLanguages = []string{"en", "pt"}

// startJobs runs the library arrangement, the metadata lookups and the page counts. River runs
// on a pool of its own with a single connection, as its SQLite driver advises:
// River's internal work runs in parallel, which SQLite only serializes, and
// the API's pool keeps serving requests meanwhile. The jobs outlive ctx, so
// that stopping lum lets the running ones finish instead of cancelling them.
func startJobs(ctx context.Context, pool *sql.DB, unitOfWorkManager *uow.Manager, sources map[documents.MetadataSourceName]documents.MetadataSource, profiles map[catalog.AgentSourceName]catalog.AgentSource, storage documents.StorageService, formats map[string]documents.PublicationFormat, configured system.Configured) (*river.Client[*sql.Tx], error) {
	pool.SetMaxOpenConns(1)

	riverWorkers := river.NewWorkers()
	if err := river.AddWorkerSafely(riverWorkers, workers.NewLibraryArrangementWorker(unitOfWorkManager, storage, configured)); err != nil {
		return nil, fmt.Errorf("failed to register the library arrangement worker: %w", err)
	}
	if err := river.AddWorkerSafely(riverWorkers, workers.NewMetadataLookupWorker(unitOfWorkManager, sources, storage, configured)); err != nil {
		return nil, fmt.Errorf("failed to register the metadata lookup worker: %w", err)
	}
	if err := river.AddWorkerSafely(riverWorkers, workers.NewAgentProfileLookupWorker(unitOfWorkManager, profiles, configured, profileLanguages)); err != nil {
		return nil, fmt.Errorf("failed to register the agent profile lookup worker: %w", err)
	}
	if err := river.AddWorkerSafely(riverWorkers, workers.NewPageCountWorker(unitOfWorkManager, storage, formats)); err != nil {
		return nil, fmt.Errorf("failed to register the page count worker: %w", err)
	}
	queues := map[string]river.QueueConfig{
		workers.QueueLibrary:  {MaxWorkers: 1},
		workers.QueueMetadata: {MaxWorkers: 1},
		workers.QueuePages:    {MaxWorkers: 1},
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
