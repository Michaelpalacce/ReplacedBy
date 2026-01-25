package main

import (
	"context"
	"database/sql"
	"embed"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Michaelpalacce/ReplacedBy/internal/handlers"
	"github.com/Michaelpalacce/ReplacedBy/internal/migration"
	"github.com/Michaelpalacce/ReplacedBy/internal/routes"
	"github.com/Michaelpalacce/ReplacedBy/internal/services"
	"github.com/Michaelpalacce/ReplacedBy/pkg/database"
	"github.com/Michaelpalacce/ReplacedBy/pkg/environment"
	"github.com/Michaelpalacce/ReplacedBy/pkg/logger"
)

// This directive tells Go to include the 'dist' folder in the binary
//
//go:embed dist
var staticFiles embed.FS

func main() {
	logger.ConfigureLogging()

	var (
		db  *sql.DB
		err error
		env *environment.Environment
		log = logger.Default()
	)

	log.Info("Parsing environment variables")
	env, err = environment.NewEnvironment()
	if err != nil {
		log.Error("error parsing environment", "err", err)
		os.Exit(1)
	}

	log.Info("Connecting to Database")

	if db, err = database.Open(
		database.WithDBName(env.MySQLDatabase),
		database.WithHost(env.MySQLHostname),
		database.WithPort(env.MySQLPort),
		database.WithUsername(env.MySQLUser),
		database.WithPassword(env.MySQLRootPassword),
	); err != nil {
		log.Error("error while extablishing connection to the database", "err", err)
		os.Exit(1)
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Error("error trying to close DB connection", "err", err)
		}
	}()

	if err := migration.Migrate(db, log.With()); err != nil {
		log.Error("failed to run migrations", "err", err)
		os.Exit(1)
	}

	// Service context for background work
	srvContext, srvCancel := context.WithCancel(context.Background())
	defer srvCancel()

	counterSvc, err := services.NewCounterService(db, log.With(), srvContext)
	if err != nil {
		log.Error("failed to create new counter service", "err", err)
		os.Exit(1)
	}

	counterHandler := *handlers.NewCounterHandler(counterSvc)
	postSvc := services.NewPostService(log.With(), db)
	postHandler := *handlers.NewPostHandler(postSvc, log.With())

	r, err := routes.SetupRouter(&counterHandler, &postHandler, staticFiles)
	if err != nil {
		log.Error("failed to create new router", "err", err)
		os.Exit(1)
	}

	srv := &http.Server{Addr: env.Port, Handler: r}

	// Ref: https://medium.com/@kittipat_1413/graceful-shutdown-in-golang-gin-a-complete-guide-130e3f075415
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Error("failed to run server", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Warn("Shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Forced shutdown", "err", err)
		os.Exit(1)
	}

	log.Info("Server exited gracefully")
}
