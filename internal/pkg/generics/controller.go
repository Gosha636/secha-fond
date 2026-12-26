// Общие хелперы для HTTP-хендлеров: приём JSON, валидация, ответ и ошибки.
package generics

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
)

type errorResponse struct {
	Error string `json:"error"`
}

// ProcessRequestJSONInJSONOut читает JSON в IncomeType, валидирует,
// передаёт в processHandler и пишет результат JSON-ом.
func ProcessRequestJSONInJSONOut[IncomeType, OutcomeType any](
	logger *slog.Logger,
	w http.ResponseWriter,
	r *http.Request,
	processHandler func(context.Context, IncomeType) (OutcomeType, error),
	validate func(IncomeType) error,
) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		handleError(w, logger, http.StatusBadRequest, err)

		return
	}

	var query IncomeType

	err = json.Unmarshal(bodyBytes, &query)
	if err != nil {
		handleError(w, logger, http.StatusBadRequest, err)

		return
	}

	if validate != nil {
		err = validate(query)
		if err != nil {
			handleError(w, logger, http.StatusBadRequest, err)

			return
		}
	}

	entity, err := processHandler(r.Context(), query)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	writeJSON(w, logger, http.StatusOK, entity)
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, statusCode int, entity any) {
	entityJSONBytes, err := json.Marshal(entity)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_, err = w.Write(entityJSONBytes)
	if err != nil {
		logger.Error("не удалось записать ответ", "error", err)
	}
}

func handleError(w http.ResponseWriter, logger *slog.Logger, statusCode int, err error) {
	logger.Error("ошибка обработки запроса", "status", statusCode, "error", err)

	body, marshalErr := json.Marshal(errorResponse{Error: err.Error()})
	if marshalErr != nil {
		http.Error(w, err.Error(), statusCode)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_, writeErr := w.Write(body)
	if writeErr != nil {
		logger.Error("не удалось записать ошибку", "error", writeErr)
	}
}
