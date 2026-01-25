package migration

import (
	"database/sql"
	"embed"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Michaelpalacce/ReplacedBy/internal/models"
	"github.com/hashicorp/go-multierror"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

var (
	lockName       = "migrations_sync"
	lockTTLSeconds = 30
)

// Migrate will run db migrations. If multiple processes are started, will perform locking to remove race conditions
func Migrate(db *sql.DB, log *slog.Logger) error {
	gotLock, err := models.Lock(db, lockName, lockTTLSeconds)
	if err != nil {
		return fmt.Errorf("error retrieving lock: %w", err)
	}
	if !gotLock {
		return Migrate(db, log)
	}
	defer models.Unlock(db, lockName)

	return doMigrate(db, log)
}

func doMigrate(db *sql.DB, log *slog.Logger) error {
	if err := createMigrationIfNotExists(db); err != nil {
		return fmt.Errorf("error ensuring migration table exists: %w", err)
	}

	migrations := []struct {
		version int64
		name    string
		file    string
	}{
		{version: 1, name: "seed_data_countries", file: "migrations/1_seed_data_countries.sql"},
		{version: 2, name: "seed_data_jobs_sectors", file: "migrations/2_seed_data_jobs_sectors.sql"},
		{version: 3, name: "create_posts_table", file: "migrations/3_create_posts_table.sql"},
	}

	log.Info("Running migrations...")

	for _, m := range migrations {
		log := log.With("name", m.name, "version", m.version, "file", m.file)

		var exists bool

		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM migrations WHERE version = ?)", m.version).Scan(&exists)
		if err != nil {
			return err
		}

		if !exists {
			log.Info("Applying migration")
			content, err := migrationFiles.ReadFile(m.file)
			if err != nil {
				return fmt.Errorf("error trying to read file(%s): %w", m.file, err)
			}

			tx, err := db.Begin()
			if err != nil {
				return err
			}

			for statement := range strings.SplitSeq(string(content), ";") {
				if strings.TrimSpace(statement) == "" {
					continue
				}
				if _, err := tx.Exec(statement); err != nil {
					return multierror.Append(err, tx.Rollback())
				}
			}

			if _, err := tx.Exec("INSERT INTO migrations (version, name) VALUES (?, ?)", m.version, m.name); err != nil {
				return multierror.Append(err, tx.Rollback())
			}

			if err := tx.Commit(); err != nil {
				log.Error("error committing transaction", "err", err)
				return fmt.Errorf("error trying to commit transaction: %w", err)
			}
		}
	}
	return nil
}

// createMigrationIfNotExists ensures that we have a migrations table
func createMigrationIfNotExists(db *sql.DB) error {
	content, err := migrationFiles.ReadFile("migrations/0_seed_migrations.sql")
	if err != nil {
		return fmt.Errorf("could not run initial migration: %w", err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("could not run initial migration: %w", err)
	}
	return nil
}
