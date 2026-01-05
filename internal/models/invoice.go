package models

import (
	"time"

	"github.com/google/uuid"
)

type InvoiceStatus string

const (
	InvoiceDraft     InvoiceStatus = "draft"
	InvoiceSent      InvoiceStatus = "sent"
	InvoiceViewed    InvoiceStatus = "viewed"
	InvoiceUnpaid    InvoiceStatus = "unpaid"
	InvoicePaid      InvoiceStatus = "paid"
	InvoiceOverdue   InvoiceStatus = "overdue"
	InvoiceCancelled InvoiceStatus = "cancelled"
)

type Invoice struct {
	ID            uuid.UUID     `db:"id" json:"id"`
	QuoteID       *uuid.UUID    `db:"quote_id" json:"quote_id,omitempty"`
	UserID        *uuid.UUID    `db:"user_id" json:"user_id,omitempty"`
	InvoiceNumber string        `db:"invoice_number" json:"invoice_number"`
	ClientName    *string       `db:"client_name" json:"client_name,omitempty"`
	ClientEmail   *string       `db:"client_email" json:"client_email,omitempty"`
	ClientAddress *string       `db:"client_address" json:"client_address,omitempty"`
	Subtotal      float64       `db:"subtotal" json:"subtotal"`
	Tax           float64       `db:"tax" json:"tax"`
	Discount      float64       `db:"discount" json:"discount"`
	Amount        float64       `db:"amount" json:"amount"` // Keep for backward compatibility
	Total         float64       `db:"total" json:"total"`
	Status        InvoiceStatus `db:"status" json:"status"`
	Notes         *string       `db:"notes" json:"notes,omitempty"`
	Terms         *string       `db:"terms" json:"terms,omitempty"`
	IssuedAt      *time.Time    `db:"issued_at" json:"issued_at,omitempty"`
	DueAt         *time.Time    `db:"due_at" json:"due_at,omitempty"`
	PaidAt        *time.Time    `db:"paid_at" json:"paid_at,omitempty"`
	CreatedBy     *uuid.UUID    `db:"created_by" json:"created_by,omitempty"`
	CreatedAt     time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time     `db:"updated_at" json:"updated_at"`
}

type InvoiceItem struct {
	ID          uuid.UUID `db:"id" json:"id"`
	InvoiceID   uuid.UUID `db:"invoice_id" json:"invoice_id"`
	Description string    `db:"description" json:"description"`
	Quantity    int       `db:"quantity" json:"quantity"`
	UnitPrice   float64   `db:"unit_price" json:"unit_price"`
	Total       float64   `db:"total" json:"total"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// CreateInvoiceRequest is the request payload for creating an invoice
type CreateInvoiceRequest struct {
	QuoteID       *uuid.UUID        `json:"quote_id"`
	UserID        *uuid.UUID        `json:"user_id"`
	ClientName    string            `json:"client_name" binding:"required"`
	ClientEmail   string            `json:"client_email" binding:"required,email"`
	ClientAddress string            `json:"client_address"`
	Tax           float64           `json:"tax"`
	Discount      float64           `json:"discount"`
	Notes         *string           `json:"notes"`
	Terms         *string           `json:"terms"`
	DueAt         *string           `json:"due_at"` // ISO 8601 format
	Items         []InvoiceItem     `json:"items" binding:"required,min=1"`
}

// UpdateInvoiceRequest is the request payload for updating an invoice
type UpdateInvoiceRequest struct {
	ClientName    string        `json:"client_name"`
	ClientEmail   string        `json:"client_email"`
	ClientAddress string        `json:"client_address"`
	Tax           float64       `json:"tax"`
	Discount      float64       `json:"discount"`
	Notes         *string       `json:"notes"`
	Terms         *string       `json:"terms"`
	DueAt         *string       `json:"due_at"`
	Status        InvoiceStatus `json:"status"`
}

// InvoiceWithItems combines invoice with its items
type InvoiceWithItems struct {
	Invoice Invoice         `json:"invoice"`
	Items   []InvoiceItem   `json:"items"`
}