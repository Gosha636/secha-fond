package handlers

import (
	"net/http"

	"secha-fond/internal/pkg/generics"
)

// SearchCompanies - POST /api/v1/companies/search.
func (h Handlers) SearchCompanies(w http.ResponseWriter, r *http.Request) {
	generics.ProcessRequestJSONInJSONOut(h.logger, w, r, h.service.SearchCompanies, validateSearchCriteria)
}
