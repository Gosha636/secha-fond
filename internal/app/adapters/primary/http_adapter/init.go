// Primary-адаптер: HTTP-сервер с API методами сервиса.
package http_adapter

import (
	"context"
	"log/slog"
	"net/http"

	"secha-fond/internal/app/adapters/primary/http_adapter/handlers"
	"secha-fond/internal/app/adapters/primary/http_adapter/router"
	"secha-fond/internal/app/application/api_service"
)

type Config struct {
	Server Server
}

type Server struct {
	Addr string
}

type HttpAdapter struct {
	logger *slog.Logger
	server *http.Server
}

func New(logger *slog.Logger, cfg Config, apiSvc *api_service.ApiService) *HttpAdapter {
	r := router.New()
	h := handlers.New(logger, apiSvc)
	r.AppendRoutes(h)

	return &HttpAdapter{
		logger: logger,
		server: &http.Server{
			Addr:    cfg.Server.Addr,
			Handler: r.Router(),
		},
	}
}

func (a *HttpAdapter) Start(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("HTTP-сервер запущен", "addr", a.server.Addr)

		err := a.server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			errCh <- err

			return
		}

		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return a.server.Shutdown(context.Background())
	}
}
