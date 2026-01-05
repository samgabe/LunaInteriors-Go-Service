package services

import (
	"fmt"
	"time"
	"lunainteriors-go/internal/models"

	"github.com/jmoiron/sqlx"
	"github.com/google/uuid"
)

type TaskService struct {
	db *sqlx.DB
}

func NewTaskService(db *sqlx.DB) *TaskService {
	return &TaskService{db: db}
}

// CreateTask adds a new task
func (s *TaskService) CreateTask(req models.CreateTaskRequest) (*models.Task, error) {
	status := req.Status
	if status == "" {
		status = "pending"
	}

	task := models.Task{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		AssignedTo:  req.AssignedTo,
		Status:      status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		DueDate:     req.DueDate,
		ProjectID:   req.ProjectID,
	}

	_, err := s.db.Exec(`
		INSERT INTO tasks (id, title, description, assigned_to, status, created_at, updated_at, due_date, project_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, task.ID, task.Title, task.Description, task.AssignedTo, task.Status, task.CreatedAt, task.UpdatedAt, task.DueDate, task.ProjectID)

	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	return &task, nil
}

// GetAllTasks returns tasks with pagination
func (s *TaskService) GetAllTasks(skip int, limit int) ([]models.Task, error) {
	var tasks []models.Task
	query := `
		SELECT id, title, description, assigned_to, status, created_at, updated_at, due_date, project_id
		FROM tasks
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	err := s.db.Select(&tasks, query, limit, skip)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks: %w", err)
	}
	return tasks, nil
}

// GetTasksByUser fetches all tasks assigned to a user
func (s *TaskService) GetTasksByUser(userID string) ([]models.Task, error) {
	var tasks []models.Task
	query := `
		SELECT id, title, description, assigned_to, status, created_at, updated_at, due_date, project_id
		FROM tasks
		WHERE assigned_to=$1
		ORDER BY created_at DESC
	`
	err := s.db.Select(&tasks, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks: %w", err)
	}

	return tasks, nil
}

// UpdateTask updates a task's fields
func (s *TaskService) UpdateTask(taskID string, req models.UpdateTaskRequest) (*models.Task, error) {
	task := models.Task{}
	err := s.db.Get(&task, `SELECT * FROM tasks WHERE id=$1`, taskID)
	if err != nil {
		return nil, fmt.Errorf("task not found")
	}

	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		task.Status = *req.Status
	}
	if req.DueDate != nil {
		task.DueDate = req.DueDate
	}
	task.UpdatedAt = time.Now()

	_, err = s.db.Exec(`
		UPDATE tasks 
		SET title=$1, description=$2, status=$3, due_date=$4, updated_at=$5 
		WHERE id=$6
	`, task.Title, task.Description, task.Status, task.DueDate, task.UpdatedAt, task.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	return &task, nil
}
