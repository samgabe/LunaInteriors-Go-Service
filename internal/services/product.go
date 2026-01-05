package services

import (
	"lunainteriors-go/internal/models"
	"github.com/jmoiron/sqlx"
)

type ProductService struct {
	DB *sqlx.DB
}

func NewProductService(db *sqlx.DB) *ProductService {
	return &ProductService{DB: db}
}

// GetAllProducts retrieves all active products
func (s *ProductService) GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	err := s.DB.Select(&products, `
		SELECT id, name, description, category, sku, unit_price, unit, 
		       stock_quantity, image_url, is_active, created_by, created_at, updated_at
		FROM products
		WHERE is_active = true
		ORDER BY category, name
	`)
	if err != nil {
		return nil, err
	}
	return products, nil
}

// GetProductsByCategory retrieves products by category
func (s *ProductService) GetProductsByCategory(category string) ([]models.Product, error) {
	var products []models.Product
	err := s.DB.Select(&products, `
		SELECT id, name, description, category, sku, unit_price, unit, 
		       stock_quantity, image_url, is_active, created_by, created_at, updated_at
		FROM products
		WHERE is_active = true AND category = $1
		ORDER BY name
	`, category)
	if err != nil {
		return nil, err
	}
	return products, nil
}

// SearchProducts searches products by name or description
func (s *ProductService) SearchProducts(query string) ([]models.Product, error) {
	var products []models.Product
	searchTerm := "%" + query + "%"
	err := s.DB.Select(&products, `
		SELECT id, name, description, category, sku, unit_price, unit, 
		       stock_quantity, image_url, is_active, created_by, created_at, updated_at
		FROM products
		WHERE is_active = true 
		  AND (name ILIKE $1 OR description ILIKE $1 OR sku ILIKE $1)
		ORDER BY name
		LIMIT 50
	`, searchTerm)
	if err != nil {
		return nil, err
	}
	return products, nil
}