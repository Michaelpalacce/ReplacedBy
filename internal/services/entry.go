package services

import (
	"database/sql"
	"log/slog"
)

type EntryService struct {
	db  *sql.DB
	log *slog.Logger
}

func NewEntryService(db *sql.DB, log *slog.Logger) *EntryService {
	return &EntryService{
		db:  db,
		log: log.With("service", "users"),
	}
}
