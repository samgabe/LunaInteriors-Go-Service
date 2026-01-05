package services

import (
	"fmt"
	"time"

	"lunainteriors-go/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type InvoiceService struct {
	DB *sqlx.DB
}

func NewInvoiceService(db *sqlx.DB) *InvoiceService {
	return &InvoiceService{DB: db}
}

// GetInvoiceByID retrieves an invoice with its items
func (s *InvoiceService) GetInvoiceByID(id uuid.UUID) (*models.Invoice, error) {
	var inv models.Invoice
	
	query := `
		SELECT id, quote_id, user_id, invoice_number, client_name, client_email, client_address,
		       subtotal, tax, discount, amount, total, status, notes, terms,
		       issued_at, due_at, paid_at, created_by, created_at, updated_at
		FROM invoices
		WHERE id = $1
	`
	
	err := s.DB.Get(&inv, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}
	
	return &inv, nil
}

// GetAllInvoices retrieves all invoices with pagination
func (s *InvoiceService) GetAllInvoices(limit, offset int) ([]models.Invoice, int, error) {
	var invoices []models.Invoice
	var total int

	// Get total count
	countQuery := "SELECT COUNT(*) FROM invoices"
	err := s.DB.Get(&total, countQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count invoices: %w", err)
	}

	// Get paginated invoices
	query := `
		SELECT id, quote_id, user_id, invoice_number, client_name, client_email, client_address,
		       subtotal, tax, discount, amount, total, status, notes, terms,
		       issued_at, due_at, paid_at, created_by, created_at, updated_at
		FROM invoices
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	
	err = s.DB.Select(&invoices, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch invoices: %w", err)
	}

	return invoices, total, nil
}

// GetInvoicesByUser retrieves all invoices for a user
func (s *InvoiceService) GetInvoicesByUser(userID uuid.UUID) ([]models.Invoice, error) {
	var invoices []models.Invoice
	
	query := `
		SELECT id, quote_id, user_id, invoice_number, client_name, client_email, client_address,
		       subtotal, tax, discount, amount, total, status, notes, terms,
		       issued_at, due_at, paid_at, created_by, created_at, updated_at
		FROM invoices
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	
	err := s.DB.Select(&invoices, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user invoices: %w", err)
	}
	
	return invoices, nil
}

// CreateInvoice creates a new invoice with items
func (s *InvoiceService) CreateInvoice(inv *models.Invoice, items []models.InvoiceItem) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Generate invoice number
	inv.InvoiceNumber, err = s.generateInvoiceNumber(tx)
	if err != nil {
		return err
	}

	inv.ID = uuid.New()
	now := time.Now()
	inv.CreatedAt = now
	inv.UpdatedAt = now
	inv.IssuedAt = &now

	// Calculate totals from items
	if len(items) > 0 {
		inv.Subtotal = 0
		for _, item := range items {
			inv.Subtotal += item.Total
		}
		inv.Total = inv.Subtotal + inv.Tax - inv.Discount
		inv.Amount = inv.Total // Keep for backward compatibility
	}

	// Insert invoice
	insertQuery := `
		INSERT INTO invoices (id, quote_id, user_id, invoice_number, client_name, client_email, client_address,
		                     subtotal, tax, discount, amount, total, status, notes, terms,
		                     issued_at, due_at, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
	`
	
	_, err = tx.Exec(insertQuery,
		inv.ID, inv.QuoteID, inv.UserID, inv.InvoiceNumber, inv.ClientName, inv.ClientEmail, inv.ClientAddress,
		inv.Subtotal, inv.Tax, inv.Discount, inv.Amount, inv.Total, inv.Status, inv.Notes, inv.Terms,
		inv.IssuedAt, inv.DueAt, inv.CreatedBy, inv.CreatedAt, inv.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert invoice: %w", err)
	}

	// Insert invoice items
	for _, item := range items {
		item.ID = uuid.New()
		item.InvoiceID = inv.ID
		item.CreatedAt = now

		itemQuery := `
			INSERT INTO invoice_items (id, invoice_id, description, quantity, unit_price, total, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`
		
		_, err = tx.Exec(itemQuery,
			item.ID, item.InvoiceID, item.Description, item.Quantity, item.UnitPrice, item.Total, item.CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert invoice item: %w", err)
		}
	}

	return tx.Commit()
}

// UpdateInvoice updates an existing invoice
func (s *InvoiceService) UpdateInvoice(inv *models.Invoice) error {
	inv.UpdatedAt = time.Now()

	query := `
		UPDATE invoices 
		SET client_name = $2, client_email = $3, client_address = $4,
		    tax = $5, discount = $6, total = $7, amount = $8, status = $9, 
		    notes = $10, terms = $11, due_at = $12, updated_at = $13
		WHERE id = $1
	`
	
	_, err := s.DB.Exec(query,
		inv.ID, inv.ClientName, inv.ClientEmail, inv.ClientAddress,
		inv.Tax, inv.Discount, inv.Total, inv.Amount, inv.Status,
		inv.Notes, inv.Terms, inv.DueAt, inv.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update invoice: %w", err)
	}

	return nil
}

// MarkInvoiceAsPaid marks an invoice as paid
func (s *InvoiceService) MarkInvoiceAsPaid(id uuid.UUID) error {
	now := time.Now()
	
	query := `
		UPDATE invoices 
		SET status = $2, paid_at = $3, updated_at = $4
		WHERE id = $1
	`
	
	_, err := s.DB.Exec(query, id, models.InvoicePaid, now, now)
	if err != nil {
		return fmt.Errorf("failed to mark invoice as paid: %w", err)
	}

	return nil
}

// DeleteInvoice deletes an invoice
func (s *InvoiceService) DeleteInvoice(id uuid.UUID) error {
	query := "DELETE FROM invoices WHERE id = $1"
	_, err := s.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete invoice: %w", err)
	}
	return nil
}

// GetInvoiceItems retrieves all items for an invoice
func (s *InvoiceService) GetInvoiceItems(invoiceID uuid.UUID) ([]models.InvoiceItem, error) {
	var items []models.InvoiceItem
	
	query := `
		SELECT id, invoice_id, description, quantity, unit_price, total, created_at
		FROM invoice_items
		WHERE invoice_id = $1
		ORDER BY created_at ASC
	`
	
	err := s.DB.Select(&items, query, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch invoice items: %w", err)
	}
	
	return items, nil
}

// CreateFromQuote creates an invoice from a quote
func (s *InvoiceService) CreateFromQuote(quoteID uuid.UUID, clientName, clientEmail, clientAddress string, terms *string, dueAt *time.Time, createdBy *uuid.UUID) (*models.Invoice, error) {
	// Get quote details
	var quote models.Quote
	quoteQuery := `
		SELECT id, project_id, subtotal, tax, discount, total, notes
		FROM quotes
		WHERE id = $1
	`
	
	err := s.DB.Get(&quote, quoteQuery, quoteID)
	if err != nil {
		return nil, fmt.Errorf("failed to get quote: %w", err)
	}

	// Get quote items
	var quoteItems []models.QuoteItem
	itemsQuery := `
		SELECT id, quote_id, description, quantity, unit_price, total
		FROM quote_items
		WHERE quote_id = $1
	`
	
	err = s.DB.Select(&quoteItems, itemsQuery, quoteID)
	if err != nil {
		return nil, fmt.Errorf("failed to get quote items: %w", err)
	}

	// Create invoice
	invoice := &models.Invoice{
		QuoteID:       &quoteID,
		ClientName:    &clientName,
		ClientEmail:   &clientEmail,
		ClientAddress: &clientAddress,
		Subtotal:      quote.Subtotal,
		Tax:           quote.Tax,
		Discount:      quote.Discount,
		Total:         quote.Total,
		Amount:        quote.Total,
		Status:        models.InvoiceDraft,
		Notes:         quote.Notes,
		Terms:         terms,
		DueAt:         dueAt,
		CreatedBy:     createdBy,
	}

	// Convert quote items to invoice items
	invoiceItems := make([]models.InvoiceItem, len(quoteItems))
	for i, qi := range quoteItems {
		invoiceItems[i] = models.InvoiceItem{
			Description: qi.Description,
			Quantity:    qi.Quantity,
			UnitPrice:   qi.UnitPrice,
			Total:       qi.Total,
		}
	}

	// Create the invoice
	err = s.CreateInvoice(invoice, invoiceItems)
	if err != nil {
		return nil, err
	}

	return invoice, nil
}

// Helper function to generate invoice number
func (s *InvoiceService) generateInvoiceNumber(tx *sqlx.Tx) (string, error) {
	var count int
	countQuery := "SELECT COUNT(*) FROM invoices WHERE EXTRACT(YEAR FROM created_at) = EXTRACT(YEAR FROM NOW())"
	err := tx.Get(&count, countQuery)
	if err != nil {
		return "", err
	}

	year := time.Now().Year()
	number := fmt.Sprintf("INV-%d-%04d", year, count+1)
	return number, nil
}

// GetInvoiceStats gets invoice statistics
func (s *InvoiceService) GetInvoiceStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	query := `
		SELECT 
			COALESCE(SUM(CASE WHEN status = 'paid' THEN total ELSE 0 END), 0) as total_paid,
			COALESCE(SUM(CASE WHEN status = 'unpaid' OR status = 'sent' OR status = 'viewed' THEN total ELSE 0 END), 0) as total_unpaid,
			COALESCE(SUM(CASE WHEN status = 'overdue' THEN total ELSE 0 END), 0) as total_overdue,
			COUNT(CASE WHEN status = 'paid' THEN 1 END) as count_paid,
			COUNT(CASE WHEN status = 'unpaid' OR status = 'sent' OR status = 'viewed' THEN 1 END) as count_unpaid,
			COUNT(CASE WHEN status = 'overdue' THEN 1 END) as count_overdue,
			COUNT(CASE WHEN status = 'draft' THEN 1 END) as count_draft
		FROM invoices
	`
	
	var totalPaid, totalUnpaid, totalOverdue float64
	var countPaid, countUnpaid, countOverdue, countDraft int
	
	err := s.DB.QueryRow(query).Scan(&totalPaid, &totalUnpaid, &totalOverdue, &countPaid, &countUnpaid, &countOverdue, &countDraft)
	if err != nil {
		return nil, err
	}

	stats["total_paid"] = totalPaid
	stats["total_unpaid"] = totalUnpaid
	stats["total_overdue"] = totalOverdue
	stats["count_paid"] = countPaid
	stats["count_unpaid"] = countUnpaid
	stats["count_overdue"] = countOverdue
	stats["count_draft"] = countDraft

	return stats, nil
}