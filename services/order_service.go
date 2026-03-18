package services

import (
	"tea-shop-backend/models"
	"tea-shop-backend/repository"
)

type OrderService struct {
	Repo *repository.OrderRepository
}

func NewOrderService() *OrderService {
	return &OrderService{
		Repo: repository.NewOrderRepository(),
	}
}

type OrderCreateRequest struct {
	Order models.Order       `json:"order"`
	Items []models.OrderItem `json:"items"`
	FromDate string `json:"from_date"`
	ToDate string `json:"to_date"`
}

func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	return s.Repo.GetAllOrders()
}

func (s *OrderService) CreateOrder(req OrderCreateRequest) error {
	return s.Repo.CreateOrder(&req.Order, req.Items)
}
