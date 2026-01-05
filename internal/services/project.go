package services

import (
	"fmt"
	"lunainteriors-go/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/google/uuid"
)

type ProjectService struct {
	db *sqlx.DB
}

func NewProjectService(db *sqlx.DB) *ProjectService {
	return &ProjectService{db: db}
}

func (s *ProjectService) CreateProject(p models.Project) (*models.Project, error) {
	p.ID = uuid.New().String()
	p.Status = models.ProjectStatusPending
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	_, err := s.db.Exec(`
		INSERT INTO projects (
			id, name, description, client_id, designer_id,
			status, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`,
		p.ID,
		p.Name,
		p.Description,
		p.ClientID,
		p.DesignerID, // ✅ pointer passed directly
		p.Status,
		p.CreatedAt,
		p.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}


func (s *ProjectService) GetProject(id string) (*models.Project, error) {
	var project models.Project
	err := s.db.Get(&project, "SELECT * FROM projects WHERE id=$1", id)
	if err != nil {
		return nil, fmt.Errorf("project not found")
	}
	return &project, nil
}

func (s *ProjectService) GetAllProjects() ([]models.Project, error) {
	var projects []models.Project
	err := s.db.Select(&projects, "SELECT * FROM projects ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func (s *ProjectService) UpdateProject(id string, update models.UpdateProjectRequest) (*models.Project, error) {
	project, err := s.GetProject(id)
	if err != nil {
		return nil, err
	}

	if update.Name != "" {
		project.Name = update.Name
	}
	if update.Description != "" {
		project.Description = update.Description
	}
	if update.Status != "" {
		project.Status = models.ProjectStatus(update.Status)
	}

	project.UpdatedAt = time.Now()

	_, err = s.db.Exec(`
		UPDATE projects SET name=$1, description=$2, status=$3, updated_at=$4 WHERE id=$5
	`, project.Name, project.Description, project.Status, project.UpdatedAt, project.ID)
	if err != nil {
		return nil, err
	}

	return project, nil
}
