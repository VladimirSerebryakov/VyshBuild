package analyze

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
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

func (c *Client) Create(ctx context.Context, submission model.CreateSubmission) (model.Report, error) {
	data, err := json.Marshal(submission)
	if err != nil {
		return model.Report{}, err
	}
	address := strings.TrimRight(c.URL, "/") + "/submissions"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(data))
	if err != nil {
		return model.Report{}, clients.Error("Analyze", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return model.Report{}, clients.Error("Analyze", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return model.Report{}, responseError(response, submission.ArtifactID)
	}
	var report model.Report
	if err := clients.DecodeJSON(response, &report); err != nil {
		return model.Report{}, clients.Error("Analyze", err)
	}
	if report.ID <= 0 || report.Submission.ID <= 0 || report.StudentID != submission.StudentID ||
		report.AssignmentID != submission.AssignmentID || report.ArtifactID != submission.ArtifactID {
		return model.Report{}, clients.Error("Analyze", fmt.Errorf("некорректные идентификаторы отчёта"))
	}
	return report, nil
}

func (c *Client) GetReport(ctx context.Context, id int64) (model.Report, error) {
	address := strings.TrimRight(c.URL, "/") + "/reports/" + strconv.FormatInt(id, 10)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return model.Report{}, clients.Error("Analyze", err)
	}
	request.Header.Set("Accept", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return model.Report{}, clients.Error("Analyze", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return model.Report{}, &model.APIError{Status: http.StatusNotFound, Code: "report_not_found", Message: "Отчёт не найден."}
	}
	if response.StatusCode != http.StatusOK {
		return model.Report{}, responseError(response, 0)
	}
	var report model.Report
	if err := clients.DecodeJSON(response, &report); err != nil {
		return model.Report{}, clients.Error("Analyze", err)
	}
	if report.ID != id || report.Submission.ID <= 0 {
		return model.Report{}, clients.Error("Analyze", fmt.Errorf("получен другой или неполный отчёт"))
	}
	return report, nil
}

func (c *Client) ListByStudent(ctx context.Context, id int64) (model.SubmissionList, error) {
	address := strings.TrimRight(c.URL, "/") + "/students/" + strconv.FormatInt(id, 10) + "/submissions"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return model.SubmissionList{}, clients.Error("Analyze", err)
	}
	request.Header.Set("Accept", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return model.SubmissionList{}, clients.Error("Analyze", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return model.SubmissionList{}, responseError(response, 0)
	}
	var result model.SubmissionList
	if err := clients.DecodeJSON(response, &result); err != nil {
		return model.SubmissionList{}, clients.Error("Analyze", err)
	}
	if result.Items == nil {
		return model.SubmissionList{}, clients.Error("Analyze", fmt.Errorf("отсутствует массив items"))
	}
	return result, nil
}

func (c *Client) ListByAssignment(ctx context.Context, id int64) (model.SubmissionList, error) {
	address := strings.TrimRight(c.URL, "/") + "/assignments/" + strconv.FormatInt(id, 10) + "/submissions"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return model.SubmissionList{}, clients.Error("Analyze", err)
	}
	request.Header.Set("Accept", "application/json")
	response, err := c.HTTP.Do(request)
	if err != nil {
		return model.SubmissionList{}, clients.Error("Analyze", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return model.SubmissionList{}, responseError(response, 0)
	}
	var result model.SubmissionList
	if err := clients.DecodeJSON(response, &result); err != nil {
		return model.SubmissionList{}, clients.Error("Analyze", err)
	}
	if result.Items == nil {
		return model.SubmissionList{}, clients.Error("Analyze", fmt.Errorf("отсутствует массив items"))
	}
	return result, nil
}
