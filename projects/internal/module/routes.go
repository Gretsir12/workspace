package module

import "github.com/go-chi/chi/v5"

func (m *Module) Routes(r chi.Router) {
	r.Get("/proj/{id}", m.Handlers.Project.Get)
	r.Post("/proj", m.Handlers.Project.Create)
	r.Put("/proj/{project_id}", m.Handlers.Project.EditProject)

	r.Get("/files", m.Handlers.File.Get)
	r.Get("/files/{project_id}", m.Handlers.File.GetAllProjectFiles)
	r.Post("/files", m.Handlers.File.Create)
	r.Put("/files", m.Handlers.File.Update)
	r.Delete("/files/{file_id}", m.Handlers.File.DeleteFile)

	r.Get("/ws", m.Handlers.Workspace.Open)
}
