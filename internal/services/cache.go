package services

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/Michaelpalacce/ReplacedByAI/internal/models"
)

type CounterCache struct {
	db       *sql.DB
	interval string
	log      *slog.Logger

	mu   sync.RWMutex
	data CountersData
}

type SectorGroup struct {
	Sector models.Sector `json:"sector"`
	Jobs   []models.Job  `json:"jobs"`
}

type CountersData struct {
	Sectors   []SectorGroup    `json:"sectors"`
	Countries []models.Country `json:"countries"`
}

// NewCounterCache Returns a new counter cache. You should not have more than one per process.
func NewCounterCache(db *sql.DB, inteval string, log *slog.Logger) *CounterCache {
	return &CounterCache{
		db:       db,
		interval: inteval,
		log:      log,
	}
}

func (c *CounterCache) Hydrate(ctx context.Context) error {
	duration, err := time.ParseDuration(c.interval)
	if err != nil {
		return fmt.Errorf("error parsing duration (%s): %w", c.interval, err)
	}

	c.log.Info("Hydrating initial data...")
	// Fetch immediately once, then on a timer
	c.fetchData()
	c.log.Info("Initial data hydration done.")

	go func() {
		t := time.NewTicker(duration)
		defer t.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				c.log.Debug("Refreshing data...")
				c.fetchData()
			}
		}
	}()

	return nil
}

// GetCounters returns counters from cache
// Note: Maps are references.
// The caller must treat this data as Read-Only.
func (c *CounterCache) GetCounters() (CountersData, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.data, nil
}

// fetchData fetches the sectors and jobs in a thread-safe manner
func (c *CounterCache) fetchData() {
	var sectorGroups []SectorGroup

	sectors, err := models.GetSectors(c.db)
	if err != nil {
		c.log.Error("Error fetching sectors", "err", err)
		return
	}

	for _, sector := range sectors {
		jobs, err := models.GetJobs(c.db, sector.ID)
		if err != nil {
			c.log.Error("Error fetching jobs for sector", "sector", sector.Slug, "err", err)
			continue
		}

		sectorGroups = append(sectorGroups, SectorGroup{
			Sector: sector,
			Jobs:   jobs,
		})
	}

	countries, err := models.GetCountries(c.db)
	if err != nil {
		c.log.Error("Error fetching countries", "err", err)
		return
	}

	c.mu.Lock()
	c.data = CountersData{
		Sectors:   sectorGroups,
		Countries: countries,
	}
	c.mu.Unlock()
}
