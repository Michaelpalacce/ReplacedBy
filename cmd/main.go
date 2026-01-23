package main

import (
	"database/sql"
	"os"

	"github.com/Michaelpalacce/ReplacedByAI/internal/handlers"
	"github.com/Michaelpalacce/ReplacedByAI/internal/migration"
	"github.com/Michaelpalacce/ReplacedByAI/internal/routes"
	"github.com/Michaelpalacce/ReplacedByAI/internal/services"
	"github.com/Michaelpalacce/ReplacedByAI/pkg/database"
	"github.com/Michaelpalacce/ReplacedByAI/pkg/environment"
	"github.com/Michaelpalacce/ReplacedByAI/pkg/logger"
)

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

	usersHandler := *handlers.NewUsersHandler(
		services.NewUsersService(db, log.With()),
	)

	counterSvc, err := services.NewCounterService(db, log.With())
	if err != nil {
		log.Error("failed to create new counter service", "err", err)
		os.Exit(1)
	}

	counterHandler := *handlers.NewCounterHandler(
		counterSvc,
	)

	r := routes.SetupRouter(
		&usersHandler,
		&counterHandler,
	)

	// @TODO: Read: https://github.com/gin-gonic/gin/blob/master/docs/doc.md#dont-trust-all-proxies
	if err := r.Run(); err != nil { // listen and serve on 0.0.0.0:${PORT} (for windows "localhost:${PORT}")
		log.Error("failed to run server", "err", err)
		os.Exit(1)
	}
}
