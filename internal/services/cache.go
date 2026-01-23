package services

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Michaelpalacce/ReplacedByAI/internal/models"
)

type CounterCache struct {
	db       *sql.DB
	interval string

	mu   sync.RWMutex
	data CountersData
}

type SectorGroup struct {
	Sector models.Sector `json:"sector"`
	Jobs   []models.Job  `json:"jobs"`
}

type CountersData struct {
	Data []SectorGroup `json:"data"` // Changed from map to slice
}

// NewCounterCache Returns a new counter cache. You should not have more than one per process.
func NewCounterCache(db *sql.DB, inteval string) *CounterCache {
	return &CounterCache{
		db:       db,
		interval: inteval,
	}
}

func (c *CounterCache) Hydrate(ctx context.Context) error {
	duration, err := time.ParseDuration(c.interval)
	if err != nil {
		return fmt.Errorf("error parsing duration (%s): %w", c.interval, err)
	}

	c.fetchData()

	go func() {
		t := time.NewTicker(duration)
		defer t.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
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
		log.Printf("Error fetching sectors: %v", err)
		return
	}

	for _, sector := range sectors {
		jobs, err := models.GetJobs(c.db, sector.ID)
		if err != nil {
			log.Printf("Error fetching jobs for sector %s: %v", sector.Slug, err)
			continue
		}

		sectorGroups = append(sectorGroups, SectorGroup{
			Sector: sector,
			Jobs:   jobs,
		})
	}

	c.mu.Lock()
	c.data = CountersData{Data: sectorGroups}
	c.mu.Unlock()
}
