package services

import (
	"errors"

	"tea-shop-backend/models"
	"tea-shop-backend/repository"
)

type AuthService struct {
	Repo *repository.AuthRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		Repo: repository.NewAuthRepository(),
	}
}

// Login validates user credentials and returns full user context (role, menus)
func (s *AuthService) Login(req models.LoginRequest, BrokerId int) (*models.LoginResponse, error) {
	// Fetch user details
	user, err := s.Repo.GetUserByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid username")
	}

	// Verify password (In a real app, use bcrypt)
	// For beginner friendly, plain text matching here
	if user.Password != req.Password {
		return nil, errors.New("invalid password")
	}

	// Fetch Role Details
	role, err := s.Repo.GetRoleByID(user.RoleID)
	var roleName string
	if err == nil {
		roleName = role.RoleName
	} else {
		roleName = "unknown"
	}

	// Fetch Menus
	roleMenus, err := s.Repo.GetMenusByRoleID(user.RoleID)
	var menus []models.MenuItem
	if err == nil {
		for _, m := range roleMenus {
			menus = append(menus, models.MenuItem{
				Name: m.MenuName,
				Path: m.MenuPath,
			})
		}
	}

	lBrokerDetails, lErr := s.Repo.GetBrokerDetails(BrokerId)
	if lErr != nil {
		return nil, lErr
	}

	// Build Response
	res := &models.LoginResponse{
		User:          *user,
		Role:          roleName,
		BrokerID:      user.BrokerID,
		Menus:         menus,
		BrokerDetails: lBrokerDetails,
	}

	return res, nil
}
