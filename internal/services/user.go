package services

import (
	"fmt"
	"lunainteriors-go/internal/models"

	"github.com/jmoiron/sqlx"
	"github.com/google/uuid"
)

// UserService handles database operations for users
type UserService struct {
	db *sqlx.DB
}

// NewUserService creates a new UserService
func NewUserService(db *sqlx.DB) *UserService {
	return &UserService{db: db}
}

// GetByID returns a user by their ID
func (s *UserService) GetByID(userID string) (*models.User, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID format")
	}

	var user models.User
	err = s.db.Get(&user, `
		SELECT id, email, first_name, last_name, phone, role, avatar_url, bio, is_active, created_at, updated_at
		FROM users
		WHERE id = $1 AND is_active = true
	`, id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetAll returns all active users with pagination
func (s *UserService) GetAll(skipStr, limitStr string) ([]models.User, error) {
	var users []models.User

	// Convert pagination parameters
	var skip, limit int
	fmt.Sscanf(skipStr, "%d", &skip)
	fmt.Sscanf(limitStr, "%d", &limit)

	err := s.db.Select(&users, `
		SELECT id, email, first_name, last_name, phone, role, avatar_url, bio, is_active, created_at, updated_at
		FROM users
		WHERE is_active = true
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, skip)

	if err != nil {
		return nil, err
	}

	return users, nil
}
