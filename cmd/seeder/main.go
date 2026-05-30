package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

type DigimonSummary struct {
	ID   int    `json:"id"`
	Href string `json:"href"` // Esta URL tiene el detalle completo
}

type DigiAPIResponse struct {
	Content  []DigimonSummary `json:"content"`
	Pageable PageableInfo     `json:"pageable"`
}

type DigimonItem struct {
	ID           int             `json:"id"`
	Name         string          `json:"name"`
	ReleaseDate  string          `json:"releaseDate"`
	Levels       json.RawMessage `json:"levels"`
	Images       json.RawMessage `json:"images"`
	Types        json.RawMessage `json:"types"`
	Attributes   json.RawMessage `json:"attributes"`
	Descriptions json.RawMessage `json:"descriptions"`
}

type PageableInfo struct {
	CurrentPage int `json:"currentPage"`
	TotalPages  int `json:"totalPages"`
}

const baseURL = "https://digi-api.com/api/v1/digimon"

func dbConnString() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://postgres:postgres@localhost:5432/digimons?sslmode=disable"
}

func main() {
	db, err := sql.Open("postgres", dbConnString())
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	currentPage := 0
	totalPages := 1
	totalSaved := 0

	fmt.Println("=== Iniciando descarga y sincronizaciòn de digimons ===")

	for currentPage < totalPages {
		url := fmt.Sprintf("%s?page=%d", baseURL, currentPage)
		fmt.Printf("Descargando página %d de %d...\n", currentPage+1, totalPages)

		saved, pages, err := processPage(db, url)
		if err != nil {
			log.Fatalf("Error procesando página %d: %v\n", currentPage+1, err)
		}
		totalPages = pages
		totalSaved += saved
		currentPage++
	}

	fmt.Printf("Total de digimons guardados: %d\n", totalSaved)
}

func processPage(db *sql.DB, url string) (saved int, totalPages int, err error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, 0, fmt.Errorf("HTTP request failed: %w", err)
	}
	body, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()
	if readErr != nil {
		return 0, 0, fmt.Errorf("reading response body: %w", readErr)
	}
	if resp.StatusCode != 200 {
		return 0, 0, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var apiResponse DigiAPIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return 0, 0, fmt.Errorf("decoding JSON: %w", err)
	}

	for _, summary := range apiResponse.Content {
		detail, err := fetchDigimonDetail(summary.Href)
		if err != nil {
			log.Printf("Error obteniendo detalle ID %d: %v", summary.ID, err)
			continue
		}
		if err := saveDigimon(db, detail); err != nil {
			log.Printf("Error guardando digimon %s: %v", detail.Name, err)
			continue
		}
		log.Printf("Digimon %s guardado exitosamente\n", detail.Name)
		saved++
	}
	return saved, apiResponse.Pageable.TotalPages, nil
}

func fetchDigimonDetail(href string) (DigimonItem, error) {
	resp, err := http.Get(href)
	if err != nil {
		return DigimonItem{}, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return DigimonItem{}, fmt.Errorf("reading detail body: %w", err)
	}

	var detail DigimonItem
	err = json.Unmarshal(body, &detail)
	return detail, err
}

func safeJSON(data json.RawMessage) string {
	if len(data) == 0 {
		return "[]"
	}
	return string(data)
}

func saveDigimon(db *sql.DB, d DigimonItem) error {
	query := `
		INSERT INTO digimons (id, name, release_date, levels, images, types, attributes, descriptions) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE 
		SET name = EXCLUDED.name, 
		    release_date = EXCLUDED.release_date,
		    levels = EXCLUDED.levels,
		    images = EXCLUDED.images,
		    types = EXCLUDED.types,
		    attributes = EXCLUDED.attributes,
		    descriptions = EXCLUDED.descriptions;
	`
	_, err := db.Exec(query,
		d.ID,
		d.Name,
		d.ReleaseDate,
		safeJSON(d.Levels),
		safeJSON(d.Images),
		safeJSON(d.Types),
		safeJSON(d.Attributes),
		safeJSON(d.Descriptions),
	)
	return err
}
