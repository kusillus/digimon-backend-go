//go:build integration

package repositories_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"digimon-backend/internal/adapters/repositories"
	"digimon-backend/internal/core/domain"

	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var db *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("digimons"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2),
		),
	)
	if err != nil {
		panic("failed to start postgres container: " + err.Error())
	}
	defer container.Terminate(ctx)

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic("failed to get connection string: " + err.Error())
	}

	db, err = sql.Open("postgres", connStr)
	if err != nil {
		panic("failed to open db: " + err.Error())
	}
	defer db.Close()

	if err := applySchema(db); err != nil {
		panic("failed to apply schema: " + err.Error())
	}

	os.Exit(m.Run())
}

func applySchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS digimons (
			id           INTEGER PRIMARY KEY,
			name         VARCHAR(255) NOT NULL,
			release_date VARCHAR(255),
			levels       JSONB,
			images       JSONB,
			types        JSONB,
			attributes   JSONB,
			descriptions JSONB
		)
	`)
	return err
}

func insertDigimon(t *testing.T, d domain.Digimon) {
	t.Helper()
	_, err := db.Exec(
		`INSERT INTO digimons (id, name, release_date, levels, images, types, attributes, descriptions)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		d.ID, d.Name, d.ReleaseDate,
		string(d.Levels), string(d.Images), string(d.Types),
		string(d.Attributes), string(d.Descriptions),
	)
	if err != nil {
		t.Fatalf("insertDigimon: %v", err)
	}
}

func cleanup(t *testing.T) {
	t.Helper()
	if _, err := db.Exec("DELETE FROM digimons"); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
}

var sampleDigimon = domain.Digimon{
	ID:           1,
	Name:         "Agumon",
	ReleaseDate:  "1997",
	Levels:       json.RawMessage(`[]`),
	Images:       json.RawMessage(`[]`),
	Types:        json.RawMessage(`[]`),
	Attributes:   json.RawMessage(`[]`),
	Descriptions: json.RawMessage(`[]`),
}

// --- GetAll ---

func TestGetAll_EmptyTable(t *testing.T) {
	cleanup(t)

	repo := repositories.NewPostgresRepository(db)
	result, err := repo.GetAll(0, 10)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(result.Data) != 0 {
		t.Errorf("expected 0 results, got %d", len(result.Data))
	}
	if result.Total != 0 {
		t.Errorf("expected total=0, got %d", result.Total)
	}
}

func TestGetAll_Pagination(t *testing.T) {
	cleanup(t)

	gabumon := domain.Digimon{
		ID: 2, Name: "Gabumon", ReleaseDate: "1997",
		Levels: json.RawMessage(`[]`), Images: json.RawMessage(`[]`),
		Types: json.RawMessage(`[]`), Attributes: json.RawMessage(`[]`),
		Descriptions: json.RawMessage(`[]`),
	}
	insertDigimon(t, sampleDigimon)
	insertDigimon(t, gabumon)

	repo := repositories.NewPostgresRepository(db)

	page0, err := repo.GetAll(0, 1)
	if err != nil {
		t.Fatalf("GetAll page 0: %v", err)
	}
	if len(page0.Data) != 1 {
		t.Errorf("page 0: expected 1 row, got %d", len(page0.Data))
	}
	if page0.Total != 2 {
		t.Errorf("total: expected 2, got %d", page0.Total)
	}
	if page0.TotalPages != 2 {
		t.Errorf("totalPages: expected 2, got %d", page0.TotalPages)
	}

	page1, err := repo.GetAll(1, 1)
	if err != nil {
		t.Fatalf("GetAll page 1: %v", err)
	}
	if len(page1.Data) != 1 {
		t.Errorf("page 1: expected 1 row, got %d", len(page1.Data))
	}
	if page1.Data[0].ID == page0.Data[0].ID {
		t.Error("page 1 returned same row as page 0")
	}
}

// --- GetByID ---

func TestGetByID_Found(t *testing.T) {
	cleanup(t)
	insertDigimon(t, sampleDigimon)

	repo := repositories.NewPostgresRepository(db)
	d, err := repo.GetByID(sampleDigimon.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if d.Name != sampleDigimon.Name {
		t.Errorf("name = %q, want %q", d.Name, sampleDigimon.Name)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	cleanup(t)

	repo := repositories.NewPostgresRepository(db)
	_, err := repo.GetByID(999)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}

// --- GetByName ---

func TestGetByName_Found(t *testing.T) {
	cleanup(t)
	insertDigimon(t, sampleDigimon)

	repo := repositories.NewPostgresRepository(db)
	d, err := repo.GetByName(sampleDigimon.Name)
	if err != nil {
		t.Fatalf("GetByName: %v", err)
	}
	if d.ID != sampleDigimon.ID {
		t.Errorf("id = %d, want %d", d.ID, sampleDigimon.ID)
	}
}

func TestGetByName_NotFound(t *testing.T) {
	cleanup(t)

	repo := repositories.NewPostgresRepository(db)
	_, err := repo.GetByName("NonExistent")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}
