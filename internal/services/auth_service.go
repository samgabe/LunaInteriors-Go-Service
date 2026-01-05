package services

import (
	"errors"

	"lunainteriors-go/internal/auth"
	"lunainteriors-go/internal/models"

	"github.com/jmoiron/sqlx"
)

type authService struct {
	db         *sqlx.DB
	jwtService *auth.JWTService
}

// AuthService defines the interface for authentication operations
type AuthService interface {
	Register(email, password, role, firstName, lastName string) (string, error)
	Login(email, password string) (string, *models.User, error)
}

// NewAuthService creates a new AuthService
func NewAuthService(db *sqlx.DB, jwtService *auth.JWTService) AuthService {
	return &authService{
		db:         db,
		jwtService: jwtService,
	}
}

// Register registers a new user and returns a JWT token
func (s *authService) Register(email, password, role, firstName, lastName string) (string, error) {
	// Check if user already exists
	var exists bool
	err := s.db.Get(&exists, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, email)
	if err != nil {
		return "", err
	}
	if exists {
		return "", errors.New("user already exists")
	}

	// Validate role
	switch role {
	case "admin", "designer", "client":
		// valid
	default:
		return "", errors.New("invalid role")
	}

	// Hash password
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", err
	}

	// Insert new user into database
	var userID string
	err = s.db.QueryRowx(
		`INSERT INTO users (email, password_hash, role, first_name, last_name)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		email,
		hash,
		role,
		firstName,
		lastName,
	).Scan(&userID)
	if err != nil {
		return "", err
	}

	// Generate JWT
	return s.jwtService.GenerateToken(userID, role)
}

// Login authenticates a user and returns a JWT token
func (s *authService) Login(email, password string) (string, *models.User, error) {
	var user models.User

	// Fetch user with required fields only
	err := s.db.Get(
		&user,
		`SELECT id, email, role, first_name, last_name, password_hash
		 FROM users
		 WHERE email = $1`,
		email,
	)
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	// Verify password
	if err := auth.CheckPassword(password, user.PasswordHash); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	// Generate JWT
	token, err := s.jwtService.GenerateToken(user.ID.String(), string(user.Role))
	if err != nil {
		return "", nil, err
	}

	// NEVER expose password hash
	user.PasswordHash = ""

	return token, &user, nil
}
