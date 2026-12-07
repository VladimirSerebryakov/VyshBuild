package store

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"strconv"
	"strings"

	"homework3/internal/analyze/model"
)

const maxArtifactSize = 10 * 1024 * 1024

type HTTPClient interface {
	Do(request *http.Request) (*http.Response, error)
}

type Client struct {
	URL  string
	HTTP HTTPClient
}

func (c *Client) GetArtifact(ctx context.Context, id int64) ([]byte, error) {
	address := strings.TrimRight(c.URL, "/") + "/artifacts/" + strconv.FormatInt(id, 10)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, failure("store_error", "Не удалось подготовить запрос файла в Store.", err)
	}
	request.Header.Set("Accept", "application/octet-stream")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, requestFailure(err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return nil, failure("artifact_not_found", "Артефакт не найден в Store.", nil)
	}
	if response.StatusCode != http.StatusOK {
		return nil, failure("store_error", "Store вернул техническую ошибку при получении файла.", fmt.Errorf("GET artifact %d: HTTP %d", id, response.StatusCode))
	}
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/octet-stream" {
		return nil, failure("store_error", "Ответ Store не соответствует контракту выдачи файла.", nil)
	}
	if response.ContentLength > maxArtifactSize {
		return nil, failure("store_error", "Файл из Store превышает допустимые 10 МиБ.", nil)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxArtifactSize+1))
	if err != nil {
		var networkError net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &networkError) && networkError.Timeout()) {
			return nil, failure("store_timeout", "Истекло время ожидания файла от Store.", err)
		}
		return nil, failure("store_error", "Не удалось прочитать файл из ответа Store.", err)
	}
	if len(data) > maxArtifactSize {
		return nil, failure("store_error", "Файл из Store превышает допустимые 10 МиБ.", nil)
	}
	return data, nil
}

func requestFailure(err error) error {
	var networkError net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &networkError) && networkError.Timeout()) {
		return failure("store_timeout", "Истекло время ожидания файла от Store.", err)
	}
	return failure("store_unavailable", "Не удалось подключиться к Store для получения файла.", err)
}

func failure(code, message string, cause error) error {
	if cause != nil {
		log.Printf("получение артефакта из Store: %v", cause)
	}
	return &model.TechnicalError{Code: code, Message: message}
}
