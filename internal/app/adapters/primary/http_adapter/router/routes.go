package router

import (
	"secha-fond/internal/app/adapters/primary/http_adapter/handlers"
)

const (
	apiPrefix = "/api/v1"
)

// AppendRoutes регистрирует API-маршруты.
func (r *Router) AppendRoutes(h *handlers.Handlers) {
	r.mux.HandleFunc("POST "+apiPrefix+"/companies/search", h.SearchCompanies)
}
