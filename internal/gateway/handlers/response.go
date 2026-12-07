package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"homework3/internal/gateway/model"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("отправить JSON-ответ Gateway: %v", err)
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	var problem *model.APIError
	if errors.As(err, &problem) {
		writeJSON(w, problem.Status, problem)
		return
	}
	log.Printf("ошибка Gateway: %v", err)
	writeJSON(w, http.StatusInternalServerError, model.APIError{Code: "internal_error", Message: "Внутренняя ошибка Gateway."})
}
