// Прикладной сервис поиска компаний: оркестрирует запросы к ГИР БО,
// фильтрацию и проверку отчётности.
package search_service

import (
	"context"
	"log/slog"

	"secha-fond/internal/app/domain/company"
)

type girboProvider interface {
	Search(ctx context.Context, okveds []string) ([]company.Company, error)
	Financials(ctx context.Context, id int64) (company.Financials, error)
}

type ecgProvider interface {
	Rating(ctx context.Context, inn string) (company.ECG, error)
}

type publicCapitalProvider interface {
	Lookup(ctx context.Context, inn string) (company.PublicCapital, error)
}

type Service struct {
	logger                *slog.Logger
	provider              girboProvider
	ecgProvider           ecgProvider
	publicCapitalProvider publicCapitalProvider
}

func New(
	logger *slog.Logger,
	provider girboProvider,
	ecgProvider ecgProvider,
	publicCapitalProvider publicCapitalProvider,
) *Service {
	return &Service{
		logger:                logger,
		provider:              provider,
		ecgProvider:           ecgProvider,
		publicCapitalProvider: publicCapitalProvider,
	}
}
