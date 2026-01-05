package handlers

import (
	"net/http"
	"strconv"
	"time"

	"lunainteriors-go/internal/models"
	"lunainteriors-go/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type InvoiceHandler struct {
	service *services.InvoiceService
}

func NewInvoiceHandler(service *services.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{
		service: service,
	}
}

// GetInvoice retrieves a single invoice by ID
// GET /invoices/:id
func (h *InvoiceHandler) GetInvoice(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid invoice ID"})
		return
	}

	invoice, err := h.service.GetInvoiceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invoice not found"})
		return
	}

	// Get invoice items
	items, err := h.service.GetInvoiceItems(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invoice items"})
		return
	}

	response := models.InvoiceWithItems{
		Invoice: *invoice,
		Items:   items,
	}

	c.JSON(http.StatusOK, response)
}

// GetAllInvoices retrieves all invoices with pagination
// GET /invoices?page=1&limit=10&status=paid
func (h *InvoiceHandler) GetAllInvoices(c *gin.Context) {
	// Parse query parameters with defaults
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")

	// Validate pagination params
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Get invoices from service
	invoices, total, err := h.service.GetAllInvoices(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invoices"})
		return
	}

	// Filter by status if provided (optional filtering)
	if status != "" {
		filtered := []models.Invoice{}
		for _, inv := range invoices {
			if string(inv.Status) == status {
				filtered = append(filtered, inv)
			}
		}
		invoices = filtered
	}

	// Return response with pagination metadata
	c.JSON(http.StatusOK, gin.H{
		"invoices": invoices,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + limit - 1) / limit,
		},
	})
}

// GetInvoicesByUser retrieves all invoices for a specific user
// GET /invoices/user/:userID
func (h *InvoiceHandler) GetInvoicesByUser(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	invoices, err := h.service.GetInvoicesByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user invoices"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"invoices": invoices})
}

// CreateInvoice creates a new invoice with items
// POST /invoices
func (h *InvoiceHandler) CreateInvoice(c *gin.Context) {
	var req models.CreateInvoiceRequest

	// Bind and validate JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate that invoice has at least one item
	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invoice must have at least one item"})
		return
	}

	// Calculate item totals (quantity * unit_price)
	for i := range req.Items {
		req.Items[i].Total = float64(req.Items[i].Quantity) * req.Items[i].UnitPrice
	}

	// Parse due date if provided (expects ISO 8601 format)
	var dueAt *time.Time
	if req.DueAt != nil {
		parsed, err := time.Parse(time.RFC3339, *req.DueAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid due date format. Use ISO 8601 (e.g., 2024-12-31T23:59:59Z)"})
			return
		}
		dueAt = &parsed
	}

	// Build invoice model
	invoice := &models.Invoice{
		QuoteID:       req.QuoteID,
		UserID:        req.UserID,
		ClientName:    &req.ClientName,
		ClientEmail:   &req.ClientEmail,
		ClientAddress: &req.ClientAddress,
		Tax:           req.Tax,
		Discount:      req.Discount,
		Status:        models.InvoiceDraft, // New invoices start as draft
		Notes:         req.Notes,
		Terms:         req.Terms,
		DueAt:         dueAt,
	}

	// Get authenticated user ID from JWT middleware context
	// This assumes your AuthMiddleware sets "userID" in the context
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(uuid.UUID); ok {
			invoice.CreatedBy = &id
		}
	}

	// Create invoice in database (handles transaction internally)
	err := h.service.CreateInvoice(invoice, req.Items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create invoice"})
		return
	}

	// Fetch the created invoice with items to return complete data
	items, _ := h.service.GetInvoiceItems(invoice.ID)

	response := models.InvoiceWithItems{
		Invoice: *invoice,
		Items:   items,
	}

	c.JSON(http.StatusCreated, response)
}

// UpdateInvoice updates an existing invoice
// PUT /invoices/:id
func (h *InvoiceHandler) UpdateInvoice(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid invoice ID"})
		return
	}

	var req models.UpdateInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get existing invoice from database
	invoice, err := h.service.GetInvoiceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invoice not found"})
		return
	}

	// Update invoice fields
	invoice.ClientName = &req.ClientName
	invoice.ClientEmail = &req.ClientEmail
	invoice.ClientAddress = &req.ClientAddress
	invoice.Tax = req.Tax
	invoice.Discount = req.Discount
	invoice.Notes = req.Notes
	invoice.Terms = req.Terms
	invoice.Status = req.Status

	// Parse and update due date if provided
	if req.DueAt != nil {
		parsed, err := time.Parse(time.RFC3339, *req.DueAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid due date format"})
			return
		}
		invoice.DueAt = &parsed
	}

	// Recalculate totals based on existing items
	items, err := h.service.GetInvoiceItems(id)
	if err == nil && len(items) > 0 {
		subtotal := 0.0
		for _, item := range items {
			subtotal += item.Total
		}
		invoice.Subtotal = subtotal
		invoice.Total = subtotal + invoice.Tax - invoice.Discount
		invoice.Amount = invoice.Total // Keep for backward compatibility
	}

	// Update invoice in database
	err = h.service.UpdateInvoice(invoice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update invoice"})
		return
	}

	c.JSON(http.StatusOK, invoice)
}

// DeleteInvoice deletes an invoice and all its items
// DELETE /invoices/:id
func (h *InvoiceHandler) DeleteInvoice(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid invoice ID"})
		return
	}

	err = h.service.DeleteInvoice(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete invoice"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Invoice deleted successfully"})
}

// MarkInvoiceAsPaid marks an invoice as paid and sets paid_at timestamp
// POST /invoices/:id/pay
func (h *InvoiceHandler) MarkInvoiceAsPaid(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid invoice ID"})
		return
	}

	err = h.service.MarkInvoiceAsPaid(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark invoice as paid"})
		return
	}

	// Fetch updated invoice to return
	invoice, _ := h.service.GetInvoiceByID(id)
	c.JSON(http.StatusOK, invoice)
}

// CreateInvoiceFromQuote creates an invoice from an existing quote
// POST /invoices/from-quote
func (h *InvoiceHandler) CreateInvoiceFromQuote(c *gin.Context) {
	var req struct {
		QuoteID       string  `json:"quote_id" binding:"required"`
		ClientName    string  `json:"client_name" binding:"required"`
		ClientEmail   string  `json:"client_email" binding:"required,email"`
		ClientAddress string  `json:"client_address"`
		Terms         *string `json:"terms"`
		DueAt         *string `json:"due_at"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quoteID, err := uuid.Parse(req.QuoteID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quote ID"})
		return
	}

	// Parse due date if provided
	var dueAt *time.Time
	if req.DueAt != nil {
		parsed, err := time.Parse(time.RFC3339, *req.DueAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid due date format"})
			return
		}
		dueAt = &parsed
	}

	// Get authenticated user ID
	var createdBy *uuid.UUID
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(uuid.UUID); ok {
			createdBy = &id
		}
	}

	// Create invoice from quote
	invoice, err := h.service.CreateFromQuote(
		quoteID,
		req.ClientName,
		req.ClientEmail,
		req.ClientAddress,
		req.Terms,
		dueAt,
		createdBy,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create invoice from quote"})
		return
	}

	// Fetch items to return complete response
	items, _ := h.service.GetInvoiceItems(invoice.ID)

	response := models.InvoiceWithItems{
		Invoice: *invoice,
		Items:   items,
	}

	c.JSON(http.StatusCreated, response)
}

// GetInvoiceStats retrieves invoice statistics
// GET /invoices/stats
func (h *InvoiceHandler) GetInvoiceStats(c *gin.Context) {
	stats, err := h.service.GetInvoiceStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}