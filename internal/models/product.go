package models

import (
	"time"
	"github.com/google/uuid"
)

type Product struct {
	ID            uuid.UUID  `db:"id" json:"id"`
	Name          string     `db:"name" json:"name"`
	Description   *string    `db:"description" json:"description,omitempty"`
	Category      *string    `db:"category" json:"category,omitempty"`
	SKU           *string    `db:"sku" json:"sku,omitempty"`
	UnitPrice     float64    `db:"unit_price" json:"unit_price"`
	Unit          string     `db:"unit" json:"unit"`
	StockQuantity int        `db:"stock_quantity" json:"stock_quantity"`
	ImageURL      *string    `db:"image_url" json:"image_url,omitempty"`
	IsActive      bool       `db:"is_active" json:"is_active"`
	CreatedBy     *uuid.UUID `db:"created_by" json:"created_by,omitempty"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
}