package store

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"

	"homework3/internal/gateway/clients"
	"homework3/internal/gateway/model"
)

type HTTPClient interface {
	Do(request *http.Request) (*http.Response, error)
}

type Client struct {
	URL  string
	HTTP HTTPClient
}

func (c *Client) Create(ctx context.Context, data []byte) (model.Artifact, error) {
	address := strings.TrimRight(c.URL, "/") + "/artifacts"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(data))
	if err != nil {
		return model.Artifact{}, clients.Error("Store", err)
	}
	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("Accept", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return model.Artifact{}, clients.Error("Store", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusServiceUnavailable {
		return model.Artifact{}, &model.APIError{
			Status: http.StatusServiceUnavailable, Code: "service_unavailable", Message: "Store временно недоступен.",
		}
	}
	if response.StatusCode == http.StatusRequestEntityTooLarge {
		return model.Artifact{}, &model.APIError{
			Status: http.StatusRequestEntityTooLarge, Code: "artifact_too_large", Message: "Размер файла превышает 10 МиБ.",
		}
	}
	if response.StatusCode != http.StatusCreated {
		return model.Artifact{}, clients.Error("Store", fmt.Errorf("POST /artifacts: HTTP %d", response.StatusCode))
	}
	var artifact model.Artifact
	if err := clients.DecodeJSON(response, &artifact); err != nil {
		return model.Artifact{}, clients.Error("Store", err)
	}
	if artifact.ID <= 0 || artifact.SizeBytes != int64(len(data)) || artifact.CreatedAt.IsZero() {
		return model.Artifact{}, clients.Error("Store", fmt.Errorf("некорректные метаданные артефакта"))
	}
	return artifact, nil
}
