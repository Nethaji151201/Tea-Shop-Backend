package services

import (
	"tea-shop-backend/models"
	"tea-shop-backend/repository"
)

type RolesRepository struct {
	Repo *repository.RolesRepository
}

func NewRolesRepository() *RolesRepository {
	return &RolesRepository{
		Repo: repository.NewRolesRepository(),
	}
}

func (s *RolesRepository) GetAllRoles() ([]models.Role, error) {
	return s.Repo.GetAllRoles()
}