package repositories

import (
	"database/sql"
	"digimon-backend/internal/core/domain"
	"digimon-backend/internal/core/ports"
)

const selectColumns = "id, name, release_date, levels, images, types, attributes, descriptions"

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) ports.DigimonRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetAll(page, limit int) (domain.PaginatedResult, error) {
	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM digimons").Scan(&total); err != nil {
		return domain.PaginatedResult{}, err
	}

	offset := page * limit
	rows, err := r.db.Query(
		"SELECT "+selectColumns+" FROM digimons ORDER BY id LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		return domain.PaginatedResult{}, err
	}
	defer rows.Close()

	digimons := make([]domain.Digimon, 0)
	for rows.Next() {
		var d domain.Digimon
		if err := rows.Scan(&d.ID, &d.Name, &d.ReleaseDate, &d.Levels, &d.Images, &d.Types, &d.Attributes, &d.Descriptions); err != nil {
			return domain.PaginatedResult{}, err
		}
		digimons = append(digimons, d)
	}

	totalPages := (total + limit - 1) / limit

	return domain.PaginatedResult{
		Data:       digimons,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (r *postgresRepository) GetByID(id int) (domain.Digimon, error) {
	var d domain.Digimon
	err := r.db.QueryRow("SELECT "+selectColumns+" FROM digimons WHERE id = $1", id).
		Scan(&d.ID, &d.Name, &d.ReleaseDate, &d.Levels, &d.Images, &d.Types, &d.Attributes, &d.Descriptions)
	return d, err
}

func (r *postgresRepository) GetByName(name string) (domain.Digimon, error) {
	var d domain.Digimon
	err := r.db.QueryRow("SELECT "+selectColumns+" FROM digimons WHERE name = $1", name).
		Scan(&d.ID, &d.Name, &d.ReleaseDate, &d.Levels, &d.Images, &d.Types, &d.Attributes, &d.Descriptions)
	return d, err
}
