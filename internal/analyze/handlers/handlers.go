package handlers

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"homework3/internal/analyze/model"
)

type Service interface {
	Create(ctx context.Context, studentID, assignmentID, artifactID int64) (model.Report, error)
	GetReport(ctx context.Context, id int64) (model.Report, error)
	ListByStudent(ctx context.Context, id int64) ([]model.SubmissionSummary, error)
	ListByAssignment(ctx context.Context, id int64) ([]model.SubmissionSummary, error)
}

type Handler struct {
	Service        Service
	RequestTimeout time.Duration
}

type createRequest struct {
	StudentID    int64 `json:"student_id"`
	AssignmentID int64 `json:"assignment_id"`
	ArtifactID   int64 `json:"artifact_id"`
}

func (h *Handler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Ожидается Content-Type application/json.")
		return
	}
	defer r.Body.Close()
	var request createRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Ожидается JSON с целочисленными student_id, assignment_id, artifact_id.")
		return
	}
	if decoder.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_request", "Тело должно содержать один JSON-объект.")
		return
	}
	if request.StudentID <= 0 || request.AssignmentID <= 0 || request.ArtifactID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "student_id, assignment_id и artifact_id должны быть положительными целыми числами в диапазоне int64.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.RequestTimeout)
	defer cancel()
	report, err := h.Service.Create(ctx, request.StudentID, request.AssignmentID, request.ArtifactID)
	if err != nil {
		writeServiceError(w, err, report.Submission)
		return
	}
	if report.Error != nil {
		status := http.StatusBadGateway
		if report.Error.Code == "artifact_not_found" {
			status = http.StatusUnprocessableEntity
		} else if report.Error.Code == "store_timeout" {
			status = http.StatusGatewayTimeout
		}
		writeJSON(w, status, errorResponse{
			Code: report.Error.Code, Message: report.Error.Message,
			ArtifactID: report.Submission.ArtifactID, SubmissionID: report.Submission.ID, ReportID: report.ID,
		})
		return
	}
	w.Header().Set("Location", "/reports/"+strconv.FormatInt(report.ID, 10))
	writeJSON(w, http.StatusCreated, reportToResponse(report))
}

func (h *Handler) GetReport(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r, "report_id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.RequestTimeout)
	defer cancel()
	report, err := h.Service.GetReport(ctx, id)
	if err != nil {
		writeServiceError(w, err, model.Submission{})
		return
	}
	writeJSON(w, http.StatusOK, reportToResponse(report))
}

func (h *Handler) ListByStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r, "student_id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.RequestTimeout)
	defer cancel()
	items, err := h.Service.ListByStudent(ctx, id)
	if err != nil {
		writeServiceError(w, err, model.Submission{})
		return
	}
	writeList(w, items)
}

func (h *Handler) ListByAssignment(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r, "assignment_id")
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.RequestTimeout)
	defer cancel()
	items, err := h.Service.ListByAssignment(ctx, id)
	if err != nil {
		writeServiceError(w, err, model.Submission{})
		return
	}
	writeList(w, items)
}

func requestID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", name+" должен быть положительным целым числом в диапазоне int64.")
		return 0, false
	}
	return id, true
}
