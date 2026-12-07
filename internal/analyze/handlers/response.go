package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"homework3/internal/analyze/model"
)

type submissionResponse struct {
	SubmissionID int64     `json:"submission_id"`
	StudentID    int64     `json:"student_id"`
	AssignmentID int64     `json:"assignment_id"`
	ArtifactID   int64     `json:"artifact_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

type checkResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type checksResponse struct {
	ZIPValid       checkResponse `json:"zip_valid"`
	NonemptyFile   checkResponse `json:"nonempty_file"`
	NonemptyGoFile checkResponse `json:"nonempty_go_file"`
}

type technicalErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type reportResponse struct {
	submissionResponse
	ReportID  int64                   `json:"report_id"`
	CreatedAt time.Time               `json:"created_at"`
	Status    string                  `json:"status"`
	Success   *bool                   `json:"success"`
	Checks    checksResponse          `json:"checks"`
	Error     *technicalErrorResponse `json:"error"`
}

type summaryResponse struct {
	submissionResponse
	Status   string `json:"status"`
	Success  *bool  `json:"success"`
	ReportID *int64 `json:"report_id"`
}

type errorResponse struct {
	Code         string `json:"code"`
	Message      string `json:"message"`
	ArtifactID   int64  `json:"artifact_id,omitempty"`
	SubmissionID int64  `json:"submission_id,omitempty"`
	ReportID     int64  `json:"report_id,omitempty"`
}

func submissionToResponse(s model.Submission) submissionResponse {
	return submissionResponse{
		SubmissionID: s.ID, StudentID: s.StudentID, AssignmentID: s.AssignmentID,
		ArtifactID: s.ArtifactID, SubmittedAt: s.SubmittedAt.UTC(),
	}
}

func reportToResponse(r model.Report) reportResponse {
	var problem *technicalErrorResponse
	if r.Error != nil {
		problem = &technicalErrorResponse{Code: r.Error.Code, Message: r.Error.Message}
	}
	return reportResponse{
		submissionResponse: submissionToResponse(r.Submission),
		ReportID:           r.ID, CreatedAt: r.CreatedAt.UTC(), Status: r.Status, Success: success(r.Status),
		Checks: checksResponse{
			ZIPValid:       checkResponse{Status: r.Checks.ZIPValid.Status, Message: r.Checks.ZIPValid.Message},
			NonemptyFile:   checkResponse{Status: r.Checks.NonemptyFile.Status, Message: r.Checks.NonemptyFile.Message},
			NonemptyGoFile: checkResponse{Status: r.Checks.NonemptyGoFile.Status, Message: r.Checks.NonemptyGoFile.Message},
		},
		Error: problem,
	}
}

func success(status string) *bool {
	if status == model.Passed || status == model.Failed {
		result := status == model.Passed
		return &result
	}
	return nil
}

func writeList(w http.ResponseWriter, submissions []model.SubmissionSummary) {
	items := make([]summaryResponse, 0, len(submissions))
	for _, s := range submissions {
		items = append(items, summaryResponse{
			submissionResponse: submissionToResponse(s.Submission),
			Status:             s.Status, Success: success(s.Status), ReportID: s.ReportID,
		})
	}
	writeJSON(w, http.StatusOK, struct {
		Items []summaryResponse `json:"items"`
	}{Items: items})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("отправить JSON-ответ Analyze: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Code: code, Message: message})
}

func writeServiceError(w http.ResponseWriter, err error, known model.Submission) {
	if errors.Is(err, model.ErrReportNotFound) {
		writeError(w, http.StatusNotFound, "report_not_found", model.ErrReportNotFound.Error())
		return
	}
	log.Printf("ошибка Analyze artifact=%d submission=%d: %v", known.ArtifactID, known.ID, err)
	response := errorResponse{
		Code: "internal_error", Message: "Внутренняя ошибка сервиса анализа.",
		ArtifactID: known.ArtifactID, SubmissionID: known.ID,
	}
	status := http.StatusInternalServerError
	if errors.Is(err, model.ErrUnavailable) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		status = http.StatusServiceUnavailable
		response.Code = "service_unavailable"
		response.Message = "Сервис анализа временно недоступен."
	}
	writeJSON(w, status, response)
}
