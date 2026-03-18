package repository

import (
	"tea-shop-backend/db"
	"tea-shop-backend/models"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (r *ProductRepository) GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	err := db.GDB.Find(&products).Error
	return products, err
}

func (r *ProductRepository) CreateProducts(pProducts []models.Product) error {
	return db.GDB.Create(&pProducts).Error
}

func (r *ProductRepository) UpdateProduct(id int, product *models.Product) error {
	return db.GDB.Model(&models.Product{}).Where("id = ?", id).Updates(product).Error
}

func (r *ProductRepository) DeleteProduct(id int) error {
	return db.GDB.Delete(&models.Product{}, id).Error
}
