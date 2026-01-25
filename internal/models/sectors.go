package models

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type Sector struct {
	ID         int    `json:"id"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	HitCounter uint64 `json:"hitCounter"`
}

func GetSectors(db *sql.DB) ([]Sector, error) {
	rows, err := db.Query("SELECT id, slug, name, hit_counter FROM sectors")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sectors []Sector

	for rows.Next() {
		var s Sector
		err = rows.Scan(&s.ID, &s.Slug, &s.Name, &s.HitCounter)
		if err != nil {
			return nil, err
		}
		sectors = append(sectors, s)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return sectors, nil
}

func DoesSectorExist(db *sql.DB, sectorID int) (bool, error) {
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sectors WHERE id = ?)", sectorID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to validate sector: %w", err)
	}
	return exists, nil
}
