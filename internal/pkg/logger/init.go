// Логгер приложения в JSON-формате, как в shippings.
package logger

import (
	"log/slog"
	"os"
)

func New() *slog.Logger {
	options := slog.HandlerOptions{Level: slog.LevelInfo}

	return slog.New(slog.NewJSONHandler(os.Stdout, &options))
}
