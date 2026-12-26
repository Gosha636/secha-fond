// Сервис поиска компаний по ОКВЭД, выручке и росту показателей (данные ГИР БО ФНС).
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"secha-fond/internal/app"
	"secha-fond/internal/app/config"
	"secha-fond/internal/pkg/logger"
)

func main() {
	l := logger.New()

	cfg, err := config.New()
	if err != nil {
		l.Error("не удалось прочитать конфигурацию", "error", err)
		os.Exit(1)
	}

	application := app.New(l, cfg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := application.StartHTTP(ctx); err != nil {
		l.Error("работа приложения завершилась с ошибкой", "error", err)
		os.Exit(1)
	}
}
