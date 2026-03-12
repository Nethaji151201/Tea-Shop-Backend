package repository

import (
	"tea-shop-backend/db"
	"tea-shop-backend/models"
)

type RolesRepository struct{}

func NewRolesRepository() *RolesRepository {
	return &RolesRepository{}
}

func (r *RolesRepository) GetAllRoles() ([]models.Role, error) {
	var roles []models.Role
	err := db.GDB.Find(&roles).Error
	return roles, err
}
