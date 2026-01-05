package models

import (
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string
type PaymentMethod string

const (
	PaymentPending    PaymentStatus = "pending"
	PaymentProcessing PaymentStatus = "processing"
	PaymentPaid       PaymentStatus = "paid"
	PaymentFailed     PaymentStatus = "failed"
	PaymentRefunded   PaymentStatus = "refunded"
	PaymentCancelled  PaymentStatus = "cancelled"
)

const (
	PaymentMethodStripe       PaymentMethod = "stripe"
	PaymentMethodPayPal       PaymentMethod = "paypal"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodCash         PaymentMethod = "cash"
	PaymentMethodCheck        PaymentMethod = "check"
)

type Payment struct {
	ID              uuid.UUID     `db:"id" json:"id"`
	InvoiceID       *uuid.UUID    `db:"invoice_id" json:"invoice_id,omitempty"`
	UserID          *uuid.UUID    `db:"user_id" json:"user_id,omitempty"`
	Amount          float64       `db:"amount" json:"amount"`
	Method          PaymentMethod `db:"method" json:"method"`
	Status          PaymentStatus `db:"status" json:"status"`
	PaymentIntentID *string       `db:"payment_intent_id" json:"payment_intent_id,omitempty"` // Stripe
	TransactionID   *string       `db:"transaction_id" json:"transaction_id,omitempty"`       // PayPal
	Currency        string        `db:"currency" json:"currency"`
	Metadata        *string       `db:"metadata" json:"metadata,omitempty"` // JSONB stored as string
	Refunded        bool          `db:"refunded" json:"refunded"`
	RefundAmount    float64       `db:"refund_amount" json:"refund_amount"`
	PaidAt          *time.Time    `db:"paid_at" json:"paid_at,omitempty"`
	CreatedAt       time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time     `db:"updated_at" json:"updated_at"`
}

// CreatePaymentRequest is the request to create a payment
type CreatePaymentRequest struct {
	InvoiceID *uuid.UUID    `json:"invoice_id"`
	Amount    float64       `json:"amount" binding:"required,gt=0"`
	Method    PaymentMethod `json:"method" binding:"required"`
	Currency  string        `json:"currency"`
}

// StripePaymentRequest for Stripe payments
type StripePaymentRequest struct {
	InvoiceID *uuid.UUID `json:"invoice_id"`
	Amount    float64    `json:"amount" binding:"required,gt=0"`
	Currency  string     `json:"currency"`
	// Frontend will send payment method from Stripe Elements
}

// StripePaymentIntentResponse
type StripePaymentIntentResponse struct {
	ClientSecret string `json:"client_secret"`
	PaymentID    string `json:"payment_id"`
}

// PayPalCreateOrderRequest
type PayPalCreateOrderRequest struct {
	InvoiceID *uuid.UUID `json:"invoice_id"`
	Amount    float64    `json:"amount" binding:"required,gt=0"`
	Currency  string     `json:"currency"`
}

// PayPalCreateOrderResponse
type PayPalCreateOrderResponse struct {
	OrderID   string `json:"order_id"`
	PaymentID string `json:"payment_id"`
}

// PayPalCaptureRequest
type PayPalCaptureRequest struct {
	OrderID   string `json:"order_id" binding:"required"`
	PaymentID string `json:"payment_id" binding:"required"`
}

// RefundPaymentRequest
type RefundPaymentRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
	Reason string  `json:"reason"`
}