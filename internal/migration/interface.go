package migration

import "database/sql"

type MigrationFunc func(db *sql.DB) error
