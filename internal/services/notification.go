package services

import (
	"time"
	"fmt"
	"lunainteriors-go/internal/models"

	"github.com/jmoiron/sqlx"
	"github.com/google/uuid"
)

type NotificationService struct {
	db *sqlx.DB
}

func NewNotificationService(db *sqlx.DB) *NotificationService {
	return &NotificationService{db: db}
}

// CreateNotification adds a new notification
func (s *NotificationService) CreateNotification(req models.CreateNotificationRequest) (*models.Notification, error) {
	notif := models.Notification{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		Message:   req.Message,
		IsRead:    false,
		CreatedAt: time.Now(),
	}

	_, err := s.db.Exec(`
		INSERT INTO notifications (id, user_id, message, is_read, created_at)
		VALUES ($1,$2,$3,$4,$5)
	`, notif.ID, notif.UserID, notif.Message, notif.IsRead, notif.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	return &notif, nil
}

// GetNotifications returns all notifications for a user
func (s *NotificationService) GetNotifications(userID string) ([]models.Notification, error) {
	var notifications []models.Notification
	err := s.db.Select(&notifications, `
		SELECT id, user_id, message, is_read, created_at
		FROM notifications
		WHERE user_id=$1
		ORDER BY created_at DESC
	`, userID)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch notifications: %w", err)
	}

	return notifications, nil
}

// MarkAsRead marks a notification as read
func (s *NotificationService) MarkAsRead(notificationID string) error {
	_, err := s.db.Exec(`
		UPDATE notifications SET is_read=true WHERE id=$1
	`, notificationID)
	return err
}
