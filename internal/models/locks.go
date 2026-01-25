package models

import (
	"database/sql"
	"fmt"
)

func Lock(db *sql.DB, lockName string, ttl int) (bool, error) {
	var locked bool
	err := db.QueryRow("SELECT GET_LOCK(?, ?);", lockName, ttl).Scan(&locked)
	if err != nil {
		return false, fmt.Errorf("failed to lock %s: %w", lockName, err)
	}
	return locked, nil
}

func Unlock(db *sql.DB, lockName string) error {
	var locked bool
	err := db.QueryRow("SELECT RELEASE_LOCK(?);", lockName).Scan(&locked)
	if err != nil {
		return fmt.Errorf("failed to unlock %s: %w", lockName, err)
	}
	return nil
}
