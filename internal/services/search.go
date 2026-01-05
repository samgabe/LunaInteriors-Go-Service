package services

import (
	
	"lunainteriors-go/internal/models"

	"github.com/jmoiron/sqlx"
)

type SearchService struct {
	db *sqlx.DB
}

func NewSearchService(db *sqlx.DB) *SearchService {
	return &SearchService{db: db}
}

func (s *SearchService) Search(query string, limit int) ([]models.SearchResult, error) {
	var results []models.SearchResult

	if limit <= 0 {
		limit = 50
	}

	// Example: search users by name/email
	var users []struct {
		ID    string `db:"id"`
		Email string `db:"email"`
	}
	err := s.db.Select(&users, `
		SELECT id, email FROM users
		WHERE email ILIKE $1
		LIMIT $2
	`, "%"+query+"%", limit)
	if err != nil {
		return nil, err
	}

	for _, u := range users {
		results = append(results, models.SearchResult{
			Type: "user",
			Data: u,
		})
	}

	// TODO: Add projects, tasks, invoices, quotes, etc.

	return results, nil
}
