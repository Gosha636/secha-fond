// API-сервис: методы, которые вызывает primary HTTP-адаптер.
package api_service

import (
	"context"
	"log/slog"

	"secha-fond/internal/app/domain/search"
)

type searchService interface {
	Search(ctx context.Context, criteria search.Criteria) (search.Result, error)
}

type ApiService struct {
	logger        *slog.Logger
	searchService searchService
}

func New(logger *slog.Logger, searchService searchService) *ApiService {
	return &ApiService{
		logger:        logger,
		searchService: searchService,
	}
}
