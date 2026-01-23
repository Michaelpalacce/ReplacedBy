package models

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

type Sector struct {
	ID         int
	Slug       string
	Name       string
	HitCounter uint64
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
