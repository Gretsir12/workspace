package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"workspaces/internal/platform/config"
	"workspaces/projects/internal/custom_errors"
	"workspaces/projects/internal/models"
	"workspaces/projects/internal/repository"

	"github.com/go-pg/pg/v10"
)

type ProjectService struct {
	r   *repository.ProjectRepository
	cfg *config.Config
}

func NewProjectService(config *config.Config, r *repository.ProjectRepository) *ProjectService {
	return &ProjectService{
		r:   r,
		cfg: config,
	}
}

func (s *ProjectService) GetProject(ctx context.Context, projectId uint32) (models.Project, error) {
	project, err := s.r.GetProjectById(ctx, projectId)
	if err != nil {
		if errors.Is(err, pg.ErrNoRows) {
			return models.Project{}, fmt.Errorf("project with id %d: %w", projectId, custom_errors.ErrProjectNotFound)
		}
		return models.Project{}, fmt.Errorf("get project %d: %w", projectId, err)
	}
	return project, nil
}

func (s *ProjectService) CreateProject(ctx context.Context, body *models.CreateProjectRequest) (models.Project, error) {
	if err := body.Validate(); err != nil {
		return models.Project{}, err
	}

	project := models.Project{
		User:         uint32(*body.OwnerID),
		Title:        *body.Title,
		Dependencies: body.Dependencies,
	}

	if err := s.r.CreateProject(ctx, &project); err != nil {
		return models.Project{}, fmt.Errorf("save project: %w", err)
	}

	if err := s.createProjectDir(&project); err != nil {
		s.rollbackProject(ctx, project.ID)
		return models.Project{}, fmt.Errorf("project %d: %w", project.ID, err)
	}

	if err := s.updateProjectPath(ctx, &project); err != nil {
		s.rollbackProject(ctx, project.ID)
		return models.Project{}, fmt.Errorf("project %d: %w", project.ID, err)
	}

	return project, nil
}

func (s *ProjectService) EditProject(ctx context.Context, projectId uint32, body *models.CreateProjectRequest) (models.Project, error) {
	if body.Title == nil {
		return models.Project{}, fmt.Errorf("%w: title is required", custom_errors.ErrInvalidProject)
	}
	if err := models.ValidateTitle(*body.Title); err != nil {
		return models.Project{}, err
	}

	project, err := s.GetProject(ctx, projectId)
	if err != nil {
		return models.Project{}, err
	}

	project.Title = *body.Title
	if body.Dependencies != nil {
		project.Dependencies = body.Dependencies
	}

	if err := s.r.UpdateProject(ctx, &project); err != nil {
		return models.Project{}, fmt.Errorf("update project %d: %w", projectId, err)
	}
	return project, nil
}

func (s *ProjectService) updateProjectPath(ctx context.Context, project *models.Project) error {
	project.Path = strconv.FormatUint(uint64(project.ID), 10) + "/" + project.Title

	if err := s.r.UpdateProject(ctx, project); err != nil {
		return fmt.Errorf("update project path: %w", err)
	}
	return nil
}

func (s *ProjectService) projectDir(id uint32) string {
	return filepath.Join(".", s.cfg.ProjectPath, strconv.FormatUint(uint64(id), 10))
}

func (s *ProjectService) createProjectDir(project *models.Project) error {
	dir := filepath.Join(s.projectDir(project.ID), project.Title)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create project directory: %w", err)
	}
	return nil
}

func (s *ProjectService) rollbackProject(ctx context.Context, id uint32) {
	// клиент мог отключиться, но убрать за собой всё равно нужно
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	if err := os.RemoveAll(s.projectDir(id)); err != nil {
		slog.ErrorContext(ctx, "rollback: remove directory", "project_id", id, "error", err)
	}
	if err := s.r.DeleteProject(ctx, id); err != nil {
		slog.ErrorContext(ctx, "rollback: delete project", "project_id", id, "error", err)
	}
}
