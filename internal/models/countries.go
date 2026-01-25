package models

import (
	"database/sql"
	"fmt"
)

type Country struct {
	ID         int    `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	HitCounter uint64 `json:"hitCounter"`
}

func GetCountries(db *sql.DB) ([]Country, error) {
	rows, err := db.Query("SELECT id, code, name, hit_counter FROM countries")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var countries []Country

	for rows.Next() {
		var c Country
		err = rows.Scan(&c.ID, &c.Code, &c.Name, &c.HitCounter)
		if err != nil {
			return nil, err
		}
		countries = append(countries, c)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return countries, nil
}

func CountryExists(db *sql.DB, countryID int) (bool, error) {
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM countries WHERE id = ?)", countryID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to validate country: %w", err)
	}

	return exists, nil
}
