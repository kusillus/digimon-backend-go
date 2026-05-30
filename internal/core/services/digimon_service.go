package services

import (
	"digimon-backend/internal/core/domain"
	"digimon-backend/internal/core/ports"
)

type service struct {
	repo ports.DigimonRepository
}

func NewDigimonService(repo ports.DigimonRepository) ports.DigimonService {
	return &service{repo: repo}
}

func (s *service) GetAll(page, limit int) (domain.PaginatedResult, error) {
	return s.repo.GetAll(page, limit)
}

func (s *service) GetByID(id int) (domain.Digimon, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetByName(name string) (domain.Digimon, error) {
	return s.repo.GetByName(name)
}
