package migration

import (
	"database/sql"
	"embed"
	"fmt"
	"log/slog"
	"strings"

	"github.com/hashicorp/go-multierror"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func Migrate(db *sql.DB, log *slog.Logger) error {
	migrations := []struct {
		version int64
		name    string
		file    string
	}{
		{version: 1, name: "seed_data", file: "migrations/1_seed_data.sql"},
	}

	log.Info("Running migrations...")

	for _, m := range migrations {
		log = log.With("name", m.name, "version", m.version, "file", m.file)

		var exists bool

		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM migrations WHERE version = ?)", m.version).Scan(&exists)
		if err != nil {
			return err
		}

		if !exists {
			log.Info("Applying migration")
			content, _ := migrationFiles.ReadFile(m.file)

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
