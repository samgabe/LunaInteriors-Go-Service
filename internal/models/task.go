package models

import "time"

// Task represents a task assigned to a user
type Task struct {
	ID          string     `db:"id" json:"id"`
	Title       string     `db:"title" json:"title"`
	Description string     `db:"description" json:"description"`
	AssignedTo  string     `db:"assigned_to" json:"assigned_to"`
	Status      string     `db:"status" json:"status"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
	DueDate     *time.Time `db:"due_date" json:"due_date,omitempty"`
	ProjectID   string     `db:"project_id" json:"project_id"`
}

// CreateTaskRequest is used to create a new task
type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description" binding:"required"`
	AssignedTo  string     `json:"assigned_to" binding:"required"`
	DueDate     *time.Time `json:"due_date"`
	ProjectID   string     `json:"project_id" binding:"required"`
	Status      string     `json:"status"` // optional, default to "pending"
}

// UpdateTaskRequest is used to update task status or details
type UpdateTaskRequest struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	Status      *string    `json:"status,omitempty"`
	DueDate     *time.Time `json:"due_date,omitempty"`
}


