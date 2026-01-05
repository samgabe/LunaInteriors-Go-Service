package handlers

import (
	"log"
	"net/http"
	"strconv"

	"lunainteriors-go/internal/models"
	"lunainteriors-go/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	Service *services.PaymentService
}

func NewPaymentHandler(service *services.PaymentService) *PaymentHandler {
	return &PaymentHandler{Service: service}
}

// GetPayment retrieves a single payment
func (h *PaymentHandler) GetPayment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment ID"})
		return
	}

	payment, err := h.Service.GetPayment(id)
	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
		return
	}

	c.JSON(http.StatusOK, payment)
}

// GetAllPayments retrieves all payments with pagination
func (h *PaymentHandler) GetAllPayments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	payments, total, err := h.Service.GetAllPayments(limit, offset)
	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch payments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"payments": payments,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}

// GetPaymentsByInvoice retrieves payments for an invoice
func (h *PaymentHandler) GetPaymentsByInvoice(c *gin.Context) {
	invoiceIDStr := c.Param("invoice_id")
	invoiceID, err := uuid.Parse(invoiceIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid invoice ID"})
		return
	}

	payments, err := h.Service.GetPaymentsByInvoice(invoiceID)
	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch payments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"payments": payments,
		"count":    len(payments),
	})
}

// GetPaymentsByUser retrieves payments for a user
func (h *PaymentHandler) GetPaymentsByUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	payments, err := h.Service.GetPaymentsByUser(userID)
	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch payments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"payments": payments,
		"count":    len(payments),
	})
}

// CreatePayment creates a basic payment record
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req models.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID"})
		return
	}

	payment := &models.Payment{
		InvoiceID: req.InvoiceID,
		UserID:    &userUUID,
		Amount:    req.Amount,
		Method:    req.Method,
		Status:    models.PaymentPending,
		Currency:  req.Currency,
	}

	if payment.Currency == "" {
		payment.Currency = "USD"
	}

	if err := h.Service.CreatePayment(payment); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create payment"})
		return
	}

	c.JSON(http.StatusCreated, payment)
}

// CreateStripePaymentIntent creates a Stripe payment intent
func (h *PaymentHandler) CreateStripePaymentIntent(c *gin.Context) {
	log.Println("💳 CreateStripePaymentIntent called")

	var req models.StripePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID"})
		return
	}

	if req.Currency == "" {
		req.Currency = "usd"
	}

	payment, clientSecret, err := h.Service.CreateStripePaymentIntent(
		userUUID,
		req.Amount,
		req.Currency,
		req.InvoiceID,
	)

	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("✅ Created Stripe payment intent for $%.2f", req.Amount)

	c.JSON(http.StatusCreated, gin.H{
		"client_secret": clientSecret,
		"payment_id":    payment.ID.String(),
		"amount":        payment.Amount,
		"currency":      payment.Currency,
	})
}

// ConfirmStripePayment confirms a Stripe payment
func (h *PaymentHandler) ConfirmStripePayment(c *gin.Context) {
	var req struct {
		PaymentIntentID string `json:"payment_intent_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.ConfirmStripePayment(req.PaymentIntentID); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "payment confirmed"})
}

// CreatePayPalOrder creates a PayPal order
func (h *PaymentHandler) CreatePayPalOrder(c *gin.Context) {
	log.Println("💰 CreatePayPalOrder called")

	var req models.PayPalCreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID"})
		return
	}

	if req.Currency == "" {
		req.Currency = "USD"
	}

	// Return and cancel URLs (adjust for your frontend)
	returnURL := c.GetHeader("Origin") + "/payments/success"
	cancelURL := c.GetHeader("Origin") + "/payments/cancel"

	payment, orderID, err := h.Service.CreatePayPalOrder(
		userUUID,
		req.Amount,
		req.Currency,
		req.InvoiceID,
		returnURL,
		cancelURL,
	)

	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("✅ Created PayPal order for $%.2f", req.Amount)

	c.JSON(http.StatusCreated, gin.H{
		"order_id":   orderID,
		"payment_id": payment.ID.String(),
		"amount":     payment.Amount,
		"currency":   payment.Currency,
	})
}

// CapturePayPalPayment captures a PayPal payment
func (h *PaymentHandler) CapturePayPalPayment(c *gin.Context) {
	var req models.PayPalCaptureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	paymentID, err := uuid.Parse(req.PaymentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment ID"})
		return
	}

	if err := h.Service.CapturePayPalPayment(paymentID, req.OrderID); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "payment captured successfully"})
}

// RefundPayment refunds a payment
func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment ID"})
		return
	}

	var req models.RefundPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.RefundPayment(id, req.Amount, req.Reason); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "payment refunded successfully"})
}

// GetPaymentStats retrieves payment statistics
func (h *PaymentHandler) GetPaymentStats(c *gin.Context) {
	stats, err := h.Service.GetPaymentStats()
	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}