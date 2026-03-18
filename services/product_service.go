package services

import (
	"tea-shop-backend/models"
	"tea-shop-backend/repository"
)

type ProductService struct {
	Repo *repository.ProductRepository
}

func NewProductService() *ProductService {
	return &ProductService{
		Repo: repository.NewProductRepository(),
	}
}

func (s *ProductService) GetAllProducts() ([]models.Product, error) {
	return s.Repo.GetAllProducts()
}

func (s *ProductService) CreateProducts(pProducts []models.Product) error {
	return s.Repo.CreateProducts(pProducts)
}

func (s *ProductService) UpdateProduct(id int, product *models.Product) error {
	return s.Repo.UpdateProduct(id, product)
}

func (s *ProductService) DeleteProduct(id int) error {
	return s.Repo.DeleteProduct(id)
}
