package handlers

import (
	"context"
	"io"
	"mime"
	"net/http"
	"strconv"

	"homework3/internal/gateway/model"
)

type Service interface {
	Create(ctx context.Context, studentID, assignmentID int64, data []byte) (model.Report, error)
	GetReport(ctx context.Context, id int64) (model.Report, error)
	ListByStudent(ctx context.Context, id int64) (model.SubmissionList, error)
	ListByAssignment(ctx context.Context, id int64) (model.SubmissionList, error)
}

type ReportTemplate interface {
	Execute(w io.Writer, data any) error
}

type Handler struct {
	Service        Service
	ReportTemplate ReportTemplate
}

func (h *Handler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		writeJSON(w, http.StatusUnsupportedMediaType, model.APIError{Code: "unsupported_media_type", Message: "Ожидается Content-Type multipart/form-data."})
		return
	}
	defer r.Body.Close()
	reader, err := r.MultipartReader()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Не удалось прочитать multipart-запрос."})
		return
	}
	var studentID, assignmentID int64
	var data []byte
	seen := make(map[string]bool)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Повреждён multipart-запрос."})
			return
		}
		name := part.FormName()
		if name != "student_id" && name != "assignment_id" && name != "file" {
			if _, err := io.Copy(io.Discard, part); err != nil {
				writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Не удалось прочитать поле запроса."})
				return
			}
			continue
		}
		if seen[name] {
			writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Поля student_id, assignment_id и file должны встречаться по одному разу."})
			return
		}
		seen[name] = true
		if name == "file" {
			data, err = io.ReadAll(io.LimitReader(part, model.MaxArtifactSize+1))
			if err != nil {
				writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Не удалось прочитать файл."})
				return
			}
			if len(data) > model.MaxArtifactSize {
				writeJSON(w, http.StatusRequestEntityTooLarge, model.APIError{Code: "artifact_too_large", Message: "Размер файла превышает 10 МиБ."})
				return
			}
			continue
		}
		value, err := io.ReadAll(part)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Не удалось прочитать идентификатор."})
			return
		}
		id, ok := parseID(w, string(value))
		if !ok {
			return
		}
		if name == "student_id" {
			studentID = id
		} else {
			assignmentID = id
		}
	}
	if !seen["student_id"] || !seen["assignment_id"] || !seen["file"] {
		writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Обязательны student_id, assignment_id и file."})
		return
	}
	report, err := h.Service.Create(r.Context(), studentID, assignmentID, data)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Location", "/reports/"+strconv.FormatInt(report.ID, 10))
	writeJSON(w, http.StatusCreated, report)
}

func (h *Handler) GetReport(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("report_id"))
	if !ok {
		return
	}
	report, err := h.Service.GetReport(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *Handler) ListByStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("student_id"))
	if !ok {
		return
	}
	result, err := h.Service.ListByStudent(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) ListByAssignment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("assignment_id"))
	if !ok {
		return
	}
	result, err := h.Service.ListByAssignment(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func parseID(w http.ResponseWriter, value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, model.APIError{Code: "invalid_request", Message: "Идентификаторы должны быть положительными целыми числами в диапазоне int64."})
		return 0, false
	}
	return id, true
}
