// HTTP-хендлеры: принимают запрос, валидируют контракт и вызывают API-сервис.
package handlers

import (
	"log/slog"

	"secha-fond/internal/app/application/api_service"
)

type Handlers struct {
	logger  *slog.Logger
	service *api_service.ApiService
}

func New(logger *slog.Logger, service *api_service.ApiService) *Handlers {
	return &Handlers{
		logger:  logger,
		service: service,
	}
}
