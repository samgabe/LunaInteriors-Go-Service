package services

import (
	"time"
	"fmt"
	"lunainteriors-go/internal/models"

	"github.com/jmoiron/sqlx"
	"github.com/google/uuid"
)

type MessageService struct {
	db *sqlx.DB
}

func NewMessageService(db *sqlx.DB) *MessageService {
	return &MessageService{db: db}
}

// SendMessage stores a new message
func (s *MessageService) SendMessage(msg models.Message) (*models.Message, error) {
	msg.ID = uuid.New().String()
	msg.IsRead = false
	msg.CreatedAt = time.Now()

	_, err := s.db.Exec(`
		INSERT INTO messages (id, sender_id, receiver_id, content, is_read, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, msg.ID, msg.SenderID, msg.ReceiverID, msg.Content, msg.IsRead, msg.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &msg, nil
}

// GetMessagesBetween fetches messages between two users
func (s *MessageService) GetMessagesBetween(user1, user2 string) ([]models.Message, error) {
	var messages []models.Message
	err := s.db.Select(&messages, `
		SELECT * FROM messages
		WHERE (sender_id=$1 AND receiver_id=$2) OR (sender_id=$2 AND receiver_id=$1)
		ORDER BY created_at ASC
	`, user1, user2)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch messages: %w", err)
	}

	return messages, nil
}

// MarkAsRead marks a message as read
func (s *MessageService) MarkAsRead(messageID string) error {
	_, err := s.db.Exec(`
		UPDATE messages SET is_read=true WHERE id=$1
	`, messageID)
	return err
}
