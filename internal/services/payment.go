package services

import (
	"context"
	"fmt"
	"time"

	"lunainteriors-go/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/plutov/paypal/v4"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/paymentintent"
	"github.com/stripe/stripe-go/v74/refund"
)

type PaymentService struct {
	DB           *sqlx.DB
	StripeKey    string
	PayPalClient *paypal.Client
}

func NewPaymentService(db *sqlx.DB, stripeKey, paypalClientID, paypalSecret string, isProduction bool) *PaymentService {
	stripe.Key = stripeKey

	// Initialize PayPal client
	var paypalClient *paypal.Client
	var err error

	if isProduction {
		paypalClient, err = paypal.NewClient(paypalClientID, paypalSecret, paypal.APIBaseLive)
	} else {
		paypalClient, err = paypal.NewClient(paypalClientID, paypalSecret, paypal.APIBaseSandBox)
	}

	if err != nil {
		// Log error but don't fail - PayPal might not be configured yet
		fmt.Printf("Warning: Failed to initialize PayPal client: %v\n", err)
	} else {
		// Get access token
		_, err = paypalClient.GetAccessToken(context.Background())
		if err != nil {
			fmt.Printf("Warning: Failed to get PayPal access token: %v\n", err)
		}
	}

	return &PaymentService{
		DB:           db,
		StripeKey:    stripeKey,
		PayPalClient: paypalClient,
	}
}

// GetPayment retrieves a payment by ID
func (s *PaymentService) GetPayment(id uuid.UUID) (*models.Payment, error) {
	var pay models.Payment

	query := `
		SELECT id, invoice_id, user_id, amount, method, status, 
		       payment_intent_id, transaction_id, currency, metadata,
		       refunded, refund_amount, paid_at, created_at, updated_at
		FROM payments
		WHERE id = $1
	`

	err := s.DB.Get(&pay, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return &pay, nil
}

// GetPaymentsByInvoice retrieves all payments for an invoice
func (s *PaymentService) GetPaymentsByInvoice(invoiceID uuid.UUID) ([]models.Payment, error) {
	var payments []models.Payment

	query := `
		SELECT id, invoice_id, user_id, amount, method, status, 
		       payment_intent_id, transaction_id, currency, metadata,
		       refunded, refund_amount, paid_at, created_at, updated_at
		FROM payments
		WHERE invoice_id = $1
		ORDER BY created_at DESC
	`

	err := s.DB.Select(&payments, query, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}

	return payments, nil
}

// GetPaymentsByUser retrieves all payments for a user
func (s *PaymentService) GetPaymentsByUser(userID uuid.UUID) ([]models.Payment, error) {
	var payments []models.Payment

	query := `
		SELECT id, invoice_id, user_id, amount, method, status, 
		       payment_intent_id, transaction_id, currency, metadata,
		       refunded, refund_amount, paid_at, created_at, updated_at
		FROM payments
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	err := s.DB.Select(&payments, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}

	return payments, nil
}

// GetAllPayments retrieves all payments with pagination
func (s *PaymentService) GetAllPayments(limit, offset int) ([]models.Payment, int, error) {
	var payments []models.Payment
	var total int

	// Get total count
	countQuery := "SELECT COUNT(*) FROM payments"
	err := s.DB.Get(&total, countQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count payments: %w", err)
	}

	// Get paginated payments
	query := `
		SELECT id, invoice_id, user_id, amount, method, status, 
		       payment_intent_id, transaction_id, currency, metadata,
		       refunded, refund_amount, paid_at, created_at, updated_at
		FROM payments
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	err = s.DB.Select(&payments, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch payments: %w", err)
	}

	return payments, total, nil
}

// CreatePayment creates a basic payment record
func (s *PaymentService) CreatePayment(pay *models.Payment) error {
	pay.ID = uuid.New()
	pay.CreatedAt = time.Now()
	pay.UpdatedAt = time.Now()

	if pay.Currency == "" {
		pay.Currency = "USD"
	}

	query := `
		INSERT INTO payments (id, invoice_id, user_id, amount, method, status, 
		                     currency, paid_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := s.DB.Exec(query,
		pay.ID, pay.InvoiceID, pay.UserID, pay.Amount, pay.Method, pay.Status,
		pay.Currency, pay.PaidAt, pay.CreatedAt, pay.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}

	return nil
}

// CreateStripePaymentIntent creates a Stripe payment intent
func (s *PaymentService) CreateStripePaymentIntent(userID uuid.UUID, amount float64, currency string, invoiceID *uuid.UUID) (*models.Payment, string, error) {
	// Convert amount to cents (Stripe uses smallest currency unit)
	amountCents := int64(amount * 100)

	if currency == "" {
		currency = "usd"
	}

	// Create payment intent
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amountCents),
		Currency: stripe.String(currency),
	}

	// Add metadata
	params.AddMetadata("user_id", userID.String())
	if invoiceID != nil {
		params.AddMetadata("invoice_id", invoiceID.String())
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create payment intent: %w", err)
	}

	// Create payment record
	payment := &models.Payment{
		ID:              uuid.New(),
		InvoiceID:       invoiceID,
		UserID:          &userID,
		Amount:          amount,
		Method:          models.PaymentMethodStripe,
		Status:          models.PaymentPending,
		PaymentIntentID: &pi.ID,
		Currency:        currency,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	query := `
		INSERT INTO payments (id, invoice_id, user_id, amount, method, status, 
		                     payment_intent_id, currency, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err = s.DB.Exec(query,
		payment.ID, payment.InvoiceID, payment.UserID, payment.Amount, payment.Method,
		payment.Status, payment.PaymentIntentID, payment.Currency, payment.CreatedAt, payment.UpdatedAt)

	if err != nil {
		return nil, "", fmt.Errorf("failed to create payment record: %w", err)
	}

	return payment, pi.ClientSecret, nil
}

// ConfirmStripePayment confirms a Stripe payment after client completes it
func (s *PaymentService) ConfirmStripePayment(paymentIntentID string) error {
	pi, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		return fmt.Errorf("failed to get payment intent: %w", err)
	}

	var status models.PaymentStatus
	switch pi.Status {
	case "succeeded":
		status = models.PaymentPaid
	case "processing":
		status = models.PaymentProcessing
	case "canceled":
		status = models.PaymentCancelled
	default:
		status = models.PaymentFailed
	}

	now := time.Now()
	var paidAt *time.Time
	if status == models.PaymentPaid {
		paidAt = &now
	}

	query := `
		UPDATE payments 
		SET status = $2, paid_at = $3, updated_at = $4
		WHERE payment_intent_id = $1
	`

	_, err = s.DB.Exec(query, paymentIntentID, status, paidAt, now)
	if err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	return nil
}

// CreatePayPalOrder creates a PayPal order
func (s *PaymentService) CreatePayPalOrder(userID uuid.UUID, amount float64, currency string, invoiceID *uuid.UUID, returnURL, cancelURL string) (*models.Payment, string, error) {
	if s.PayPalClient == nil {
		return nil, "", fmt.Errorf("PayPal client not initialized")
	}

	if currency == "" {
		currency = "USD"
	}

	// Create payment record first
	payment := &models.Payment{
		ID:        uuid.New(),
		InvoiceID: invoiceID,
		UserID:    &userID,
		Amount:    amount,
		Method:    models.PaymentMethodPayPal,
		Status:    models.PaymentPending,
		Currency:  currency,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	query := `
		INSERT INTO payments (id, invoice_id, user_id, amount, method, status, 
		                     currency, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := s.DB.Exec(query,
		payment.ID, payment.InvoiceID, payment.UserID, payment.Amount, payment.Method,
		payment.Status, payment.Currency, payment.CreatedAt, payment.UpdatedAt)

	if err != nil {
		return nil, "", fmt.Errorf("failed to create payment: %w", err)
	}

	// Create PayPal order
	order, err := s.PayPalClient.CreateOrder(
		context.Background(),
		paypal.OrderIntentCapture,
		[]paypal.PurchaseUnitRequest{
			{
				Amount: &paypal.PurchaseUnitAmount{
					Currency: currency,
					Value:    fmt.Sprintf("%.2f", amount),
				},
				ReferenceID: payment.ID.String(),
			},
		},
		nil, // <-- IMPORTANT: do not send payment_source
		&paypal.ApplicationContext{
			BrandName:          "Luna Interiors",
			LandingPage:        "NO_PREFERENCE",
			UserAction:         "PAY_NOW",
			ShippingPreference: "NO_SHIPPING",
			Locale:             "en-US",
			ReturnURL:          returnURL,
			CancelURL:          cancelURL,
		},
	)

	if err != nil {
		return nil, "", fmt.Errorf("failed to create PayPal order: %w", err)
	}

	// Update payment with transaction ID
	updateQuery := `UPDATE payments SET transaction_id = $1, updated_at = $2 WHERE id = $3`
	_, err = s.DB.Exec(updateQuery, order.ID, time.Now(), payment.ID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to update payment with order ID: %w", err)
	}

	transactionID := order.ID
	payment.TransactionID = &transactionID

	return payment, order.ID, nil
}

// CapturePayPalPayment captures a PayPal payment
func (s *PaymentService) CapturePayPalPayment(paymentID uuid.UUID, orderID string) error {
	if s.PayPalClient == nil {
		return fmt.Errorf("PayPal client not initialized")
	}

	// Capture the order
	capture, err := s.PayPalClient.CaptureOrder(context.Background(), orderID, paypal.CaptureOrderRequest{})
	if err != nil {
		// Update payment status to failed
		s.DB.Exec(`UPDATE payments SET status = $1, updated_at = $2 WHERE id = $3`,
			models.PaymentFailed, time.Now(), paymentID)
		return fmt.Errorf("failed to capture PayPal order: %w", err)
	}

	// Check capture status
	if capture.Status != "COMPLETED" {
		return fmt.Errorf("PayPal capture not completed: %s", capture.Status)
	}

	// Update payment record
	now := time.Now()
	query := `
		UPDATE payments 
		SET status = $2, transaction_id = $3, paid_at = $4, updated_at = $5
		WHERE id = $1
	`

	_, err = s.DB.Exec(query, paymentID, models.PaymentPaid, orderID, now, now)
	if err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	return nil
}

// RefundPayment refunds a payment
func (s *PaymentService) RefundPayment(paymentID uuid.UUID, amount float64, reason string) error {
	// Get the payment
	payment, err := s.GetPayment(paymentID)
	if err != nil {
		return err
	}

	if payment.Status != models.PaymentPaid {
		return fmt.Errorf("cannot refund unpaid payment")
	}

	if payment.Method == models.PaymentMethodStripe && payment.PaymentIntentID != nil {
		// Refund via Stripe
		amountCents := int64(amount * 100)

		params := &stripe.RefundParams{
			PaymentIntent: payment.PaymentIntentID,
			Amount:        stripe.Int64(amountCents),
		}

		if reason != "" {
			params.Reason = stripe.String("requested_by_customer")
		}

		_, err := refund.New(params)
		if err != nil {
			return fmt.Errorf("failed to create Stripe refund: %w", err)
		}
	} else if payment.Method == models.PaymentMethodPayPal && payment.TransactionID != nil {
		// Refund via PayPal
		if s.PayPalClient == nil {
			return fmt.Errorf("PayPal client not initialized")
		}

		// Get capture ID from order
		order, err := s.PayPalClient.GetOrder(context.Background(), *payment.TransactionID)
		if err != nil {
			return fmt.Errorf("failed to get PayPal order: %w", err)
		}

		if len(order.PurchaseUnits) == 0 || len(order.PurchaseUnits[0].Payments.Captures) == 0 {
			return fmt.Errorf("no captures found for PayPal order")
		}

		captureID := order.PurchaseUnits[0].Payments.Captures[0].ID

		// Create refund
		_, err = s.PayPalClient.RefundCapture(
			context.Background(),
			captureID,
			paypal.RefundCaptureRequest{
				Amount: &paypal.Money{
					Currency: payment.Currency,
					Value:    fmt.Sprintf("%.2f", amount),
				},
			},
		)

		if err != nil {
			return fmt.Errorf("failed to create PayPal refund: %w", err)
		}
	}

	// Update payment record
	query := `
		UPDATE payments 
		SET refunded = true, refund_amount = $2, status = $3, updated_at = $4
		WHERE id = $1
	`

	_, err = s.DB.Exec(query, paymentID, amount, models.PaymentRefunded, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	return nil
}

// GetPaymentStats gets payment statistics
func (s *PaymentService) GetPaymentStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	query := `
		SELECT 
			COALESCE(SUM(CASE WHEN status = 'paid' THEN amount ELSE 0 END), 0) as total_paid,
			COALESCE(SUM(CASE WHEN status = 'pending' THEN amount ELSE 0 END), 0) as total_pending,
			COALESCE(SUM(CASE WHEN refunded = true THEN refund_amount ELSE 0 END), 0) as total_refunded,
			COUNT(CASE WHEN status = 'paid' THEN 1 END) as count_paid,
			COUNT(CASE WHEN status = 'pending' THEN 1 END) as count_pending,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as count_failed
		FROM payments
	`

	var totalPaid, totalPending, totalRefunded float64
	var countPaid, countPending, countFailed int

	err := s.DB.QueryRow(query).Scan(&totalPaid, &totalPending, &totalRefunded, &countPaid, &countPending, &countFailed)
	if err != nil {
		return nil, err
	}

	stats["total_paid"] = totalPaid
	stats["total_pending"] = totalPending
	stats["total_refunded"] = totalRefunded
	stats["count_paid"] = countPaid
	stats["count_pending"] = countPending
	stats["count_failed"] = countFailed

	return stats, nil
}
