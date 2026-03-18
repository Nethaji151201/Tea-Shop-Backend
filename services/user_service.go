package services

import (
	"tea-shop-backend/models"
	"tea-shop-backend/repository"
)

type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		Repo: repository.NewUserRepository(),
	}
}

func (s *UserService) GetAllUsers(brokerID int) ([]models.User, error) {
	return s.Repo.GetAllUsers(brokerID)
}

func (s *UserService) CreateUser(user *models.User) error {
	return s.Repo.CreateUser(user)
}

func (s *UserService) UpdateUser(id int, user *models.User) error {
	return s.Repo.UpdateUser(id, user)
}

func (s *UserService) UpdateUserStatus(id int) error {
	return s.Repo.UpdateUserStatus(id)
}
