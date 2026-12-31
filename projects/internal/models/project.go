package models

import (
	"fmt"
	"math"
	"strings"

	"workspaces/projects/internal/custom_errors"
)

type CreateProjectRequest struct {
	Title        *string  `json:"title"`
	OwnerID      *int64   `json:"owner_id"`
	Dependencies []string `json:"dependencies"`
}

func (r *CreateProjectRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: empty body", custom_errors.ErrInvalidProject)
	}

	var problems []string

	if r.Title == nil {
		problems = append(problems, "title is required")
	} else if err := ValidateTitle(*r.Title); err != nil {
		problems = append(problems, "title is empty or contains a path")
	}

	if r.OwnerID == nil {
		problems = append(problems, "owner_id is required")
	} else if *r.OwnerID <= 0 || *r.OwnerID > math.MaxUint32 {
		problems = append(problems, "owner_id is out of range")
	}

	if len(r.Dependencies) == 0 {
		problems = append(problems, "dependencies must not be empty")
	}

	if len(problems) > 0 {
		return fmt.Errorf("%w: %s", custom_errors.ErrInvalidProject, strings.Join(problems, "; "))
	}
	return nil
}

func ValidateTitle(title string) error {
	t := strings.TrimSpace(title)
	if t == "" || t == "." || t == ".." || strings.ContainsAny(t, `/\`) {
		return fmt.Errorf("%w: title must be non-empty and must not be a path", custom_errors.ErrInvalidProject)
	}
	return nil
}

type Project struct {
	ID           uint32   `json:"id"`
	User         uint32   `json:"user"`
	Title        string   `json:"title"`
	Path         string   `json:"path"`
	Dependencies []string `json:"dependencies"`

	WorkspaceId uint32 `json:"workspace_id"`
}
