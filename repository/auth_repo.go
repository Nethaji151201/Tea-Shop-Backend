package repository

import (
	"tea-shop-backend/db"
	"tea-shop-backend/models"
)

// AuthRepository handles database operations for authentication
type AuthRepository struct{}

func NewAuthRepository() *AuthRepository {
	return &AuthRepository{}
}

// GetUserByUsername fetches a user to authenticate
func (r *AuthRepository) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	result := db.GDB.Where("username = ? AND status = ?", username, "Y").First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// GetRoleByID fetches role details
func (r *AuthRepository) GetRoleByID(roleID int) (*models.Role, error) {
	var role models.Role
	result := db.GDB.First(&role, roleID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &role, nil
}

// GetMenusByRoleID fetches all menus assigned to a role
func (r *AuthRepository) GetMenusByRoleID(roleID int) ([]models.RoleMenu, error) {
	var menus []models.RoleMenu
	result := db.GDB.Where("role_id = ?", roleID).Order("display_order asc").Find(&menus)
	if result.Error != nil {
		return nil, result.Error
	}
	return menus, nil
}
