package services

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
)

type CounterService struct {
	db    *sql.DB
	log   *slog.Logger
	cache *CounterCache
}

func NewCounterService(db *sql.DB, log *slog.Logger, ctx context.Context) (*CounterService, error) {
	counterCache := NewCounterCache(db, "10s", log)
	if err := counterCache.Hydrate(ctx); err != nil { // context should be eventually cancellabel from system <C-c>
		return nil, fmt.Errorf("could not hydrate cache with data: %w", err)
	}

	return &CounterService{
		db:    db,
		log:   log.With("service", "counter"),
		cache: counterCache,
	}, nil
}

// GetCounters returns all the counters in a response. Why? In order NOT to fetch them on each page refresh, they are fetched every n
// seconds and cached. We can afford it as they are not that many :)
func (s *CounterService) GetCounters() (CountersData, error) {
	return s.cache.GetCounters()
}
