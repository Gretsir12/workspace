package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"workspaces/internal/platform/httpserver"
	"workspaces/projects/internal/custom_errors"
	"workspaces/projects/internal/models"
	"workspaces/projects/internal/service"
)

type ProjectHandler struct {
	s *service.ProjectService
}

func NewProjectHandler(service *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		s: service,
	}
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := parseID(r, "id")
	if err != nil {
		writeError(ctx, w, "get project", err)
		return
	}

	project, err := h.s.GetProject(ctx, id)
	if err != nil {
		writeError(ctx, w, "get project", err)
		return
	}

	writeJSON(ctx, w, http.StatusOK, project)
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	body, err := decodeProject(r)
	if err != nil {
		writeError(ctx, w, "create project", err)
		return
	}

	project, err := h.s.CreateProject(ctx, &body)
	if err != nil {
		writeError(ctx, w, "create project", err)
		return
	}

	writeJSON(ctx, w, http.StatusCreated, project)
}

func (h *ProjectHandler) EditProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := parseID(r, "project_id")
	if err != nil {
		writeError(ctx, w, "edit project", err)
		return
	}

	body, err := decodeProject(r)
	if err != nil {
		writeError(ctx, w, "edit project", err)
		return
	}

	project, err := h.s.EditProject(ctx, id, &body)
	if err != nil {
		writeError(ctx, w, "edit project", err)
		return
	}

	writeJSON(ctx, w, http.StatusOK, project)
}

// writeError логирует ошибку и отвечает клиенту.
// Детали ошибок 500 остаются только в логах.
func writeError(ctx context.Context, w http.ResponseWriter, op string, err error) {
	status := custom_errors.StatusFromError(err)
	level, msg := slog.LevelWarn, err.Error()
	if status >= http.StatusInternalServerError {
		level, msg = slog.LevelError, "internal server error"
	}

	slog.Log(ctx, level, op+" failed", "error", err, "status", status)
	httpserver.ResponseError(w, msg, status)
}

func writeJSON(ctx context.Context, w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.ErrorContext(ctx, "encode response", "error", err)
	}
}

func parseID(r *http.Request, name string) (uint32, error) {
	id, err := strconv.ParseUint(r.PathValue(name), 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%w: bad %s: %w", custom_errors.ErrInvalidQuery, name, err)
	}
	return uint32(id), nil
}

func decodeProject(r *http.Request) (models.CreateProjectRequest, error) {
	var body models.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return body, fmt.Errorf("%w: decode body: %w", custom_errors.ErrInvalidProject, err)
	}
	return body, nil
}
