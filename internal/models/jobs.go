package models

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type Job struct {
	ID         int    `json:"id"`
	SectorID   int    `json:"sectorId"`
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	HitCounter uint64 `json:"hitCounter"`
}

func GetJobs(db *sql.DB, sectorID int) ([]Job, error) {
	rows, err := db.Query("SELECT id, sector_id, slug, title, hit_counter FROM jobs WHERE sector_id=?", sectorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []Job

	for rows.Next() {
		var j Job
		err = rows.Scan(&j.ID, &j.SectorID, &j.Slug, &j.Title, &j.HitCounter)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return jobs, nil
}

func DoesJobExistInSector(db *sql.DB, sectorID, jobID int) (bool, error) {
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM jobs WHERE id = ? AND sector_id = ?)", jobID, sectorID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to validate job: %w", err)
	}

	return exists, nil
}
