package ports

import "digimon-backend/internal/core/domain"

type DigimonRepository interface {
	GetAll(page, limit int) (domain.PaginatedResult, error)
	GetByID(id int) (domain.Digimon, error)
	GetByName(name string) (domain.Digimon, error)
	// Create(d domain.Digimon) (domain.Digimon, error)
	// Update(d domain.Digimon) (domain.Digimon, error)
	// Delete(id int) error
}

type DigimonService interface {
	GetAll(page, limit int) (domain.PaginatedResult, error)
	GetByID(id int) (domain.Digimon, error)
	GetByName(name string) (domain.Digimon, error)
	// Create(d domain.Digimon) (domain.Digimon, error)
	// Update(d domain.Digimon) (domain.Digimon, error)
	// Delete(id int) error
}
