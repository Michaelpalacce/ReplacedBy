package models

type Post struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	CountryID   int    `json:"countryId,omitempty"`
	SectorID    int    `json:"sectorId"`
	JobID       int    `json:"jobId"`
	Message     string `json:"message"`
	Approved    bool   `json:"approved"`
	CountryName string `json:"countryName,omitempty"`
	SectorName  string `json:"sectorName,omitempty"`
	JobTitle    string `json:"jobTitle,omitempty"`
}
