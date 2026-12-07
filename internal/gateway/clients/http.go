package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"strings"

	"homework3/internal/gateway/model"
)

func DecodeJSON(response *http.Response, destination any) error {
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return errors.New("ожидается Content-Type application/json")
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, destination)
}

func Error(service string, err error) *model.APIError {
	log.Printf("ошибка обращения к %s: %v", service, err)
	problem := &model.APIError{
		Status: http.StatusBadGateway, Code: strings.ToLower(service) + "_error",
		Message: fmt.Sprintf("Сервис %s вернул некорректный ответ.", service),
	}
	var networkError net.Error
	network := errors.As(err, &networkError)
	switch {
	case errors.Is(err, context.DeadlineExceeded) || (network && networkError.Timeout()):
		problem.Status = http.StatusGatewayTimeout
		problem.Code = strings.ToLower(service) + "_timeout"
		problem.Message = fmt.Sprintf("Истекло время ожидания ответа %s. Результат операции может быть неизвестен.", service)
	case network || errors.Is(err, context.Canceled):
		problem.Code = strings.ToLower(service) + "_unavailable"
		problem.Message = fmt.Sprintf("Не удалось получить ответ %s. Результат операции может быть неизвестен.", service)
	}
	return problem
}
