package models

import (
	"time"

	"github.com/google/uuid"
)

type Quote struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	ProjectID   uuid.UUID  `db:"project_id" json:"project_id"`
	QuoteNumber string     `db:"quote_number" json:"quote_number"`
	Subtotal    float64    `db:"subtotal" json:"subtotal"`
	Tax         float64    `db:"tax" json:"tax"`
	Discount    float64    `db:"discount" json:"discount"`
	Total       float64    `db:"total" json:"total"`
	Notes       *string    `db:"notes" json:"notes,omitempty"`
	ValidUntil  *time.Time `db:"valid_until" json:"valid_until,omitempty"`
	CreatedBy   *uuid.UUID `db:"created_by" json:"created_by,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type QuoteItem struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	QuoteID     uuid.UUID  `db:"quote_id" json:"quote_id"`
	Description string     `db:"description" json:"description"`
	Quantity    int        `db:"quantity" json:"quantity"`
	UnitPrice   float64    `db:"unit_price" json:"unit_price"`
	Total       float64    `db:"total" json:"total"`
	ProductID   *uuid.UUID `db:"product_id" json:"product_id,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
}