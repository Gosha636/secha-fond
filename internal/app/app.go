// Сборка приложения: конфиг, адаптеры, сервисы.
package app

import (
	"context"
	"log/slog"

	"secha-fond/internal/app/adapters/primary/http_adapter"
	"secha-fond/internal/app/adapters/secondary/providers/ecg_provider"
	"secha-fond/internal/app/adapters/secondary/providers/girbo_provider"
	"secha-fond/internal/app/adapters/secondary/providers/public_capital_provider"
	"secha-fond/internal/app/application/api_service"
	"secha-fond/internal/app/application/search_service"
	"secha-fond/internal/app/config"
)

type App struct {
	httpAdapter *http_adapter.HttpAdapter
}

func New(logger *slog.Logger, cfg config.Config) *App {
	providers := cfg.Adapters.Secondary.Providers

	girboClient := girbo_provider.New(providers.GirboProvider)
	ecgClient := ecg_provider.New(providers.ECGProvider)
	publicCapitalClient := public_capital_provider.New(providers.PublicCapitalProvider)

	searchSvc := search_service.New(logger, girboClient, ecgClient, publicCapitalClient)
	apiSvc := api_service.New(logger, searchSvc)

	return &App{
		httpAdapter: http_adapter.New(logger, cfg.Adapters.Primary.HttpAdapter, apiSvc),
	}
}

func (a *App) StartHTTP(ctx context.Context) error {
	return a.httpAdapter.Start(ctx)
}
