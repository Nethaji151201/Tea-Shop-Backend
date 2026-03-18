package repository

import (
	"tea-shop-backend/db"
	"tea-shop-backend/models"
)

type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) GetAllUsers(brokerID int) ([]models.User, error) {
	var users []models.User
	err := db.GDB.Where("broker_id = ? AND status = ?", brokerID, "Y").Find(&users).Error
	return users, err
}

func (r *UserRepository) CreateUser(user *models.User) error {
	return db.GDB.Create(user).Error
}

func (r *UserRepository) UpdateUser(id int, user *models.User) error {
	return db.GDB.Model(&models.User{}).Where("id = ?", id).Updates(user).Error
}

func (r *UserRepository) DeleteUser(id int) error {
	return db.GDB.Delete(&models.User{}, id).Error
}

func (r *UserRepository) UpdateUserStatus(id int) error {
	return db.GDB.Model(&models.User{}).
		Where("id = ?", id).
		Update("status", "N").Error
}
