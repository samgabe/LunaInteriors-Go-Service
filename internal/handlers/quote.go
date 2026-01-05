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

type QuoteHandler struct {
	Service *services.QuoteService
}

func NewQuoteHandler(s *services.QuoteService) *QuoteHandler {
	return &QuoteHandler{Service: s}
}

// CreateQuoteRequest is the request payload for creating a quote
type CreateQuoteRequest struct {
	ProjectID  uuid.UUID            `json:"project_id" binding:"required"`
	Tax        float64              `json:"tax"`
	Discount   float64              `json:"discount"`
	Notes      *string              `json:"notes"`
	ValidUntil *string              `json:"valid_until"`
	Items      []models.QuoteItem   `json:"items" binding:"required,min=1"`
}

// GetAllQuotes retrieves all quotes with pagination
func (h *QuoteHandler) GetAllQuotes(c *gin.Context) {
	log.Println("📋 GetAllQuotes called")
	
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	log.Printf("📄 Page: %d, Limit: %d", page, limit)

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	log.Printf("🔍 Calling service with limit=%d, offset=%d", limit, offset)
	
	quotes, total, err := h.Service.GetAllQuotes(limit, offset)
	if err != nil {
		log.Printf("❌ ERROR in GetAllQuotes: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch quotes"})
		return
	}

	log.Printf("✅ Successfully fetched %d quotes (total: %d)", len(quotes), total)

	c.JSON(http.StatusOK, gin.H{
		"quotes": quotes,
		"total":  total,
		"page":   page,
		"limit":  limit,
	})
}

// GetQuote retrieves a single quote with its items
func (h *QuoteHandler) GetQuote(c *gin.Context) {
	log.Println("📋 GetQuote called")
	
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("❌ Invalid quote ID: %s", idStr)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quote ID"})
		return
	}

	log.Printf("🔍 Fetching quote: %s", id)

	quote, err := h.Service.GetQuoteByID(id)
	if err != nil {
		log.Printf("❌ ERROR fetching quote: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "quote not found"})
		return
	}

	// Get quote items
	items, err := h.Service.GetQuoteItems(id)
	if err != nil {
		log.Printf("❌ ERROR fetching items: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch quote items"})
		return
	}

	log.Printf("✅ Successfully fetched quote with %d items", len(items))

	c.JSON(http.StatusOK, gin.H{
		"quote": quote,
		"items": items,
	})
}

// GetQuotesByProject retrieves all quotes for a project
func (h *QuoteHandler) GetQuotesByProject(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project ID"})
		return
	}

	quotes, err := h.Service.GetQuotesByProject(projectID)
	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch quotes"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"quotes": quotes,
		"count":  len(quotes),
	})
}

// CreateQuote creates a new quote
func (h *QuoteHandler) CreateQuote(c *gin.Context) {
	log.Println("📋 CreateQuote called")
	
	var req CreateQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Bind error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get creator from context
	creatorID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	creatorUUID, err := uuid.Parse(creatorID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID"})
		return
	}

	quote := &models.Quote{
		ProjectID:  req.ProjectID,
		Tax:        req.Tax,
		Discount:   req.Discount,
		Notes:      req.Notes,
		CreatedBy:  &creatorUUID,
	}

	// Calculate item totals
	for i := range req.Items {
		req.Items[i].Total = float64(req.Items[i].Quantity) * req.Items[i].UnitPrice
	}

	if err := h.Service.CreateQuote(quote, req.Items); err != nil {
		log.Printf("❌ ERROR creating quote: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Fetch the created quote with items
	items, _ := h.Service.GetQuoteItems(quote.ID)

	c.JSON(http.StatusCreated, gin.H{
		"quote": quote,
		"items": items,
	})
}

// UpdateQuote updates an existing quote
func (h *QuoteHandler) UpdateQuote(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quote ID"})
		return
	}

	var quote models.Quote
	if err := c.ShouldBindJSON(&quote); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quote.ID = id

	if err := h.Service.UpdateQuote(&quote); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, quote)
}

// DeleteQuote deletes a quote
func (h *QuoteHandler) DeleteQuote(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quote ID"})
		return
	}

	if err := h.Service.DeleteQuote(id); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "quote deleted successfully"})
}

// GetQuoteItems retrieves items for a quote
func (h *QuoteHandler) GetQuoteItems(c *gin.Context) {
	quoteIDStr := c.Param("id")
	quoteID, err := uuid.Parse(quoteIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quote ID"})
		return
	}

	items, err := h.Service.GetQuoteItems(quoteID)
	if err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch items"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"count": len(items),
	})
}

// AddQuoteItem adds a new item to a quote
func (h *QuoteHandler) AddQuoteItem(c *gin.Context) {
	quoteIDStr := c.Param("id")
	quoteID, err := uuid.Parse(quoteIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quote ID"})
		return
	}

	var item models.QuoteItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item.QuoteID = quoteID

	if err := h.Service.AddQuoteItem(&item); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// UpdateQuoteItem updates a quote item
func (h *QuoteHandler) UpdateQuoteItem(c *gin.Context) {
	itemIDStr := c.Param("item_id")
	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
		return
	}

	var item models.QuoteItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item.ID = itemID

	if err := h.Service.UpdateQuoteItem(&item); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, item)
}

// DeleteQuoteItem deletes a quote item
func (h *QuoteHandler) DeleteQuoteItem(c *gin.Context) {
	quoteIDStr := c.Param("id")
	itemIDStr := c.Param("item_id")

	quoteID, err := uuid.Parse(quoteIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quote ID"})
		return
	}

	itemID, err := uuid.Parse(itemIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item ID"})
		return
	}

	if err := h.Service.DeleteQuoteItem(itemID, quoteID); err != nil {
		log.Printf("❌ ERROR: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "item deleted successfully"})
}