package main

import (
	"database/sql"
	"log/slog"
	"os"

	"github.com/Michaelpalacce/ReplacedByAI/internal/handlers"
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
	)

	slog.Info("Parsing environment variables")
	env, err = environment.NewEnvironment()
	if err != nil {
		slog.Error("error parsing environment", "err", err)
		os.Exit(1)
	}

	slog.Info("Connecting to Database")

	if db, err = database.Open(
		database.WithDBName(env.MySQLDatabase),
		database.WithHost(env.MySQLHostname),
		database.WithPort(env.MySQLPort),
		database.WithUsername(env.MySQLUser),
		database.WithPassword(env.MySQLRootPassword),
	); err != nil {
		slog.Error("error while extablishing connection to the database", "err", err)
		os.Exit(1)
	}

	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("error trying to close DB connection", "err", err)
		}
	}()

	usersHandler := *handlers.NewUsersHandler(
		services.NewUsersService(db, slog.Default()),
	)

	r := routes.SetupRouter(
		usersHandler,
	)

	// @TODO: Read: https://github.com/gin-gonic/gin/blob/master/docs/doc.md#dont-trust-all-proxies
	if err := r.Run(); err != nil { // listen and serve on 0.0.0.0:${PORT} (for windows "localhost:${PORT}")
		slog.Error("failed to run server", "err", err)
		os.Exit(1)
	}
}
