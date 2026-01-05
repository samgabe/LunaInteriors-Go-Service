package services

import (
	
	"lunainteriors-go/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/google/uuid"
)

type FileService struct {
	db *sqlx.DB
}

func NewFileService(db *sqlx.DB) *FileService {
	return &FileService{db: db}
}

func (s *FileService) SaveFile(userID, name, url string) (*models.File, error) {
	file := models.File{
		ID:        uuid.New().String(),
		UserID:    userID,
		Name:      name,
		URL:       url,
		CreatedAt: time.Now(),
	}

	_, err := s.db.Exec(`
		INSERT INTO files (id, user_id, name, url, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, file.ID, file.UserID, file.Name, file.URL, file.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &file, nil
}
