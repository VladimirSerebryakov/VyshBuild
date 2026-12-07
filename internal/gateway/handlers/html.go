package handlers

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
)

func (h *Handler) GetReportHTML(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("report_id"))
	if !ok {
		return
	}
	report, err := h.Service.GetReport(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if h.ReportTemplate == nil {
		writeServiceError(w, fmt.Errorf("HTML-шаблон отчёта не подключён"))
		return
	}
	var page bytes.Buffer
	if err := h.ReportTemplate.Execute(&page, report); err != nil {
		writeServiceError(w, fmt.Errorf("сформировать HTML отчёта %d: %w", id, err))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := w.Write(page.Bytes()); err != nil {
		log.Printf("отправить HTML отчёта %d: %v", id, err)
	}
}
