package services

import (
	"fmt"
	"time"

	"lunainteriors-go/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type QuoteService struct {
	DB *sqlx.DB
}

func NewQuoteService(db *sqlx.DB) *QuoteService {
	return &QuoteService{DB: db}
}

// GetQuoteByID retrieves a quote with its items
func (s *QuoteService) GetQuoteByID(id uuid.UUID) (*models.Quote, error) {
	var q models.Quote
	
	// Select only the columns that exist in both DB and model
	query := `
		SELECT id, project_id, quote_number, subtotal, tax, discount, total, 
		       notes, valid_until, created_by, created_at, updated_at
		FROM quotes 
		WHERE id = $1
	`
	
	err := s.DB.Get(&q, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get quote: %w", err)
	}
	
	return &q, nil
}

// GetAllQuotes retrieves all quotes with pagination
func (s *QuoteService) GetAllQuotes(limit, offset int) ([]models.Quote, int, error) {
	var quotes []models.Quote
	var total int

	// Get total count
	countQuery := "SELECT COUNT(*) FROM quotes"
	err := s.DB.Get(&total, countQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count quotes: %w", err)
	}

	// Get paginated quotes - explicitly list columns
	query := `
		SELECT id, project_id, quote_number, subtotal, tax, discount, total, 
		       notes, valid_until, created_by, created_at, updated_at
		FROM quotes
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	
	err = s.DB.Select(&quotes, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch quotes: %w", err)
	}

	return quotes, total, nil
}

// GetQuotesByProject retrieves all quotes for a specific project
func (s *QuoteService) GetQuotesByProject(projectID uuid.UUID) ([]models.Quote, error) {
	var quotes []models.Quote
	
	query := `
		SELECT id, project_id, quote_number, subtotal, tax, discount, total, 
		       notes, valid_until, created_by, created_at, updated_at
		FROM quotes
		WHERE project_id = $1
		ORDER BY created_at DESC
	`
	
	err := s.DB.Select(&quotes, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch project quotes: %w", err)
	}
	
	return quotes, nil
}

// CreateQuote creates a new quote with items
func (s *QuoteService) CreateQuote(q *models.Quote, items []models.QuoteItem) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Generate quote number if not provided
	if q.QuoteNumber == "" {
		q.QuoteNumber, err = s.generateQuoteNumber(tx)
		if err != nil {
			return err
		}
	}

	q.ID = uuid.New()
	q.CreatedAt = time.Now()
	q.UpdatedAt = time.Now()

	// Calculate totals from items if not provided
	if len(items) > 0 {
		q.Subtotal = 0
		for _, item := range items {
			q.Subtotal += item.Total
		}
		q.Total = q.Subtotal + q.Tax - q.Discount
	}

	// Insert quote
	insertQuery := `
		INSERT INTO quotes (id, project_id, quote_number, subtotal, tax, discount, total, 
		                   notes, valid_until, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	
	_, err = tx.Exec(insertQuery, 
		q.ID, q.ProjectID, q.QuoteNumber, q.Subtotal, q.Tax, q.Discount, q.Total,
		q.Notes, q.ValidUntil, q.CreatedBy, q.CreatedAt, q.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert quote: %w", err)
	}

	// Insert quote items
	for _, item := range items {
		item.ID = uuid.New()
		item.QuoteID = q.ID
		item.CreatedAt = time.Now()

		itemQuery := `
			INSERT INTO quote_items (id, quote_id, description, quantity, unit_price, total, product_id, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`
		
		_, err = tx.Exec(itemQuery,
			item.ID, item.QuoteID, item.Description, item.Quantity, item.UnitPrice, item.Total, item.ProductID, item.CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert quote item: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// UpdateQuote updates an existing quote
func (s *QuoteService) UpdateQuote(q *models.Quote) error {
	q.UpdatedAt = time.Now()

	query := `
		UPDATE quotes 
		SET project_id = $2, quote_number = $3, subtotal = $4, tax = $5, discount = $6, 
		    total = $7, notes = $8, valid_until = $9, updated_at = $10
		WHERE id = $1
	`
	
	_, err := s.DB.Exec(query,
		q.ID, q.ProjectID, q.QuoteNumber, q.Subtotal, q.Tax, q.Discount, q.Total,
		q.Notes, q.ValidUntil, q.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update quote: %w", err)
	}

	return nil
}

// DeleteQuote deletes a quote (cascade deletes items)
func (s *QuoteService) DeleteQuote(id uuid.UUID) error {
	query := "DELETE FROM quotes WHERE id = $1"
	_, err := s.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete quote: %w", err)
	}
	return nil
}

// GetQuoteItems retrieves all items for a quote
func (s *QuoteService) GetQuoteItems(quoteID uuid.UUID) ([]models.QuoteItem, error) {
	var items []models.QuoteItem
	
	query := `
		SELECT id, quote_id, description, quantity, unit_price, total, product_id, created_at
		FROM quote_items
		WHERE quote_id = $1
		ORDER BY created_at ASC
	`
	
	err := s.DB.Select(&items, query, quoteID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch quote items: %w", err)
	}
	
	return items, nil
}

// AddQuoteItem adds a new item to a quote
func (s *QuoteService) AddQuoteItem(item *models.QuoteItem) error {
	item.ID = uuid.New()
	item.CreatedAt = time.Now()
	item.Total = float64(item.Quantity) * item.UnitPrice

	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Insert item
	insertQuery := `
		INSERT INTO quote_items (id, quote_id, description, quantity, unit_price, total, product_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	
	_, err = tx.Exec(insertQuery,
		item.ID, item.QuoteID, item.Description, item.Quantity, item.UnitPrice, item.Total, item.ProductID, item.CreatedAt)
	if err != nil {
		return err
	}

	// Recalculate quote totals
	err = s.recalculateQuoteTotals(tx, item.QuoteID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// UpdateQuoteItem updates a quote item
func (s *QuoteService) UpdateQuoteItem(item *models.QuoteItem) error {
	item.Total = float64(item.Quantity) * item.UnitPrice

	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	updateQuery := `
		UPDATE quote_items 
		SET description = $2, quantity = $3, unit_price = $4, total = $5, product_id = $6
		WHERE id = $1
	`
	
	_, err = tx.Exec(updateQuery,
		item.ID, item.Description, item.Quantity, item.UnitPrice, item.Total, item.ProductID)
	if err != nil {
		return err
	}

	// Recalculate quote totals
	err = s.recalculateQuoteTotals(tx, item.QuoteID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// DeleteQuoteItem removes an item from a quote
func (s *QuoteService) DeleteQuoteItem(itemID, quoteID uuid.UUID) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	deleteQuery := "DELETE FROM quote_items WHERE id = $1"
	_, err = tx.Exec(deleteQuery, itemID)
	if err != nil {
		return err
	}

	// Recalculate quote totals
	err = s.recalculateQuoteTotals(tx, quoteID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// Helper function to generate quote number
func (s *QuoteService) generateQuoteNumber(tx *sqlx.Tx) (string, error) {
	var count int
	countQuery := "SELECT COUNT(*) FROM quotes WHERE EXTRACT(YEAR FROM created_at) = EXTRACT(YEAR FROM NOW())"
	err := tx.Get(&count, countQuery)
	if err != nil {
		return "", err
	}

	year := time.Now().Year()
	number := fmt.Sprintf("Q-%d-%04d", year, count+1)
	return number, nil
}

// Helper function to recalculate quote totals
func (s *QuoteService) recalculateQuoteTotals(tx *sqlx.Tx, quoteID uuid.UUID) error {
	var subtotal float64
	subtotalQuery := "SELECT COALESCE(SUM(total), 0) FROM quote_items WHERE quote_id = $1"
	err := tx.Get(&subtotal, subtotalQuery, quoteID)
	if err != nil {
		return err
	}

	// Get current tax and discount
	var quote models.Quote
	quoteQuery := "SELECT tax, discount FROM quotes WHERE id = $1"
	err = tx.Get(&quote, quoteQuery, quoteID)
	if err != nil {
		return err
	}

	total := subtotal + quote.Tax - quote.Discount

	updateQuery := `
		UPDATE quotes 
		SET subtotal = $2, total = $3, updated_at = $4
		WHERE id = $1
	`
	
	_, err = tx.Exec(updateQuery, quoteID, subtotal, total, time.Now())

	return err
}