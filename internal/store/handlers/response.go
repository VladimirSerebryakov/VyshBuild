package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"homework3/internal/store/model"
)

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("отправить JSON-ответ Store: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Code: code, Message: message})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrArtifactNotFound):
		writeError(w, http.StatusNotFound, "artifact_not_found", model.ErrArtifactNotFound.Error())
	case errors.Is(err, model.ErrArtifactTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "artifact_too_large", model.ErrArtifactTooLarge.Error())
	default:
		log.Printf("ошибка Store: %v", err)
		if errors.Is(err, model.ErrUnavailable) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			writeError(w, http.StatusServiceUnavailable, "service_unavailable", "Хранилище артефактов временно недоступно.")
		} else {
			writeError(w, http.StatusInternalServerError, "internal_error", "Внутренняя ошибка хранилища артефактов.")
		}
	}
}
