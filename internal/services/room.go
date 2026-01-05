package services

import (
	"time"
	"lunainteriors-go/internal/models"
	"github.com/jmoiron/sqlx"
	"github.com/google/uuid"
)

type RoomService struct {
	db *sqlx.DB
}

func NewRoomService(db *sqlx.DB) *RoomService {
	return &RoomService{db: db}
}

func (s *RoomService) CreateRoom(name, createdBy string) (*models.Room, error) {
	room := models.Room{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedBy: createdBy,
		CreatedAt: time.Now(),
	}

	_, err := s.db.Exec(`
		INSERT INTO rooms (id, name, created_by, created_at)
		VALUES ($1, $2, $3, $4)
	`, room.ID, room.Name, room.CreatedBy, room.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &room, nil
}
