package domain

import "encoding/json"

type Digimon struct {
	ID           int             `json:"id"`
	Name         string          `json:"name"`
	ReleaseDate  string          `json:"releaseDate"`
	Levels       json.RawMessage `json:"levels"`
	Images       json.RawMessage `json:"images"`
	Types        json.RawMessage `json:"types"`
	Attributes   json.RawMessage `json:"attributes"`
	Descriptions json.RawMessage `json:"descriptions"`
}

type PaginatedResult struct {
	Data       []Digimon `json:"data"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	Total      int       `json:"total"`
	TotalPages int       `json:"totalPages"`
}
