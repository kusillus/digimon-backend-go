package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"digimon-backend/internal/core/domain"
	"digimon-backend/internal/core/ports"

	"github.com/gofiber/fiber/v2"
)

// mockService implements ports.DigimonService using function fields.
// Each test sets only the functions it needs.
type mockService struct {
	getAllFn     func(page, limit int) (domain.PaginatedResult, error)
	getByIDFn   func(int) (domain.Digimon, error)
	getByNameFn func(string) (domain.Digimon, error)
}

func (m *mockService) GetAll(page, limit int) (domain.PaginatedResult, error) {
	return m.getAllFn(page, limit)
}
func (m *mockService) GetByID(id int) (domain.Digimon, error)     { return m.getByIDFn(id) }
func (m *mockService) GetByName(n string) (domain.Digimon, error) { return m.getByNameFn(n) }

func newTestApp(svc ports.DigimonService) *fiber.App {
	app := fiber.New()
	h := NewHTTPHandler(svc)
	app.Get("/digimons", h.GetAll)
	app.Get("/digimons/name/:name", h.GetByName)
	app.Get("/digimons/:id", h.GetByID)
	return app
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

func TestGetAll(t *testing.T) {
	okFn := func(page, limit int) (domain.PaginatedResult, error) {
		return domain.PaginatedResult{
			Data:       []domain.Digimon{sampleDigimon},
			Page:       page,
			Limit:      limit,
			Total:      1,
			TotalPages: 1,
		}, nil
	}
	errFn := func(page, limit int) (domain.PaginatedResult, error) {
		return domain.PaginatedResult{}, errors.New("db error")
	}

	tests := []struct {
		name       string
		url        string
		setupFn    func(int, int) (domain.PaginatedResult, error)
		wantStatus int
		wantLen    int
	}{
		{
			name:       "returns paginated result with defaults",
			url:        "/digimons",
			setupFn:    okFn,
			wantStatus: http.StatusOK,
			wantLen:    1,
		},
		{
			name:       "accepts valid limit=20",
			url:        "/digimons?limit=20",
			setupFn:    okFn,
			wantStatus: http.StatusOK,
		},
		{
			name:       "rejects invalid limit=7",
			url:        "/digimons?limit=7",
			setupFn:    okFn,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "rejects negative page",
			url:        "/digimons?page=-1",
			setupFn:    okFn,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "returns 500 on service error",
			url:        "/digimons",
			setupFn:    errFn,
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(&mockService{getAllFn: tt.setupFn})

			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK && tt.wantLen > 0 {
				var result domain.PaginatedResult
				if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if len(result.Data) != tt.wantLen {
					t.Errorf("data len = %d, want %d", len(result.Data), tt.wantLen)
				}
			}
		})
	}
}

// --- GetByID ---

func TestGetByID(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		setupFn    func(int) (domain.Digimon, error)
		wantStatus int
	}{
		{
			name:       "returns digimon on valid id",
			url:        "/digimons/1",
			setupFn:    func(int) (domain.Digimon, error) { return sampleDigimon, nil },
			wantStatus: http.StatusOK,
		},
		{
			name:       "returns 400 on non-numeric id",
			url:        "/digimons/abc",
			setupFn:    nil,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "returns 404 when not found",
			url:        "/digimons/999",
			setupFn:    func(int) (domain.Digimon, error) { return domain.Digimon{}, sql.ErrNoRows },
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "returns 500 on internal error",
			url:        "/digimons/1",
			setupFn:    func(int) (domain.Digimon, error) { return domain.Digimon{}, errors.New("db down") },
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(&mockService{getByIDFn: tt.setupFn})

			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

// --- GetByName ---

func TestGetByName(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		setupFn    func(string) (domain.Digimon, error)
		wantStatus int
	}{
		{
			name:       "returns digimon on valid name",
			url:        "/digimons/name/Agumon",
			setupFn:    func(string) (domain.Digimon, error) { return sampleDigimon, nil },
			wantStatus: http.StatusOK,
		},
		{
			name:       "returns 404 when not found",
			url:        "/digimons/name/unknown",
			setupFn:    func(string) (domain.Digimon, error) { return domain.Digimon{}, sql.ErrNoRows },
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "returns 500 on internal error",
			url:        "/digimons/name/Agumon",
			setupFn:    func(string) (domain.Digimon, error) { return domain.Digimon{}, errors.New("db down") },
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp(&mockService{getByNameFn: tt.setupFn})

			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

// verifyErrorBody checks that the response body contains an "error" key.
func verifyErrorBody(t *testing.T, body io.Reader) {
	t.Helper()
	var result map[string]string
	if err := json.NewDecoder(body).Decode(&result); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if _, ok := result["error"]; !ok {
		t.Error("response body missing \"error\" key")
	}
}
