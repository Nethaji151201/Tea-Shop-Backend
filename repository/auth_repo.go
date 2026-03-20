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

func (r *AuthRepository) GetBrokerDetails(brokerID int) (models.BrokerDetails, error) {
	var brokerDetails models.BrokerDetails
	// result := db.GDB.Where("broker_id = ?", brokerID).First(&brokerDetails)
	result := db.GDB.Table(`ts_brokers_master tbm `).
		Select(`tbm.id as broker_id, tbm.broker_name , tbd.logo `).
		Joins(`join ts_brokers_details tbd on tbm.id = tbd.broker_Id`).
		Where("tbm.id = ?", brokerID).
		Scan(&brokerDetails)
	if result.Error != nil {
		return brokerDetails, result.Error
	}
	return brokerDetails, nil
}
