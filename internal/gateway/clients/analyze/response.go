package analyze

import (
	"fmt"
	"net/http"

	"homework3/internal/gateway/clients"
	"homework3/internal/gateway/model"
)

func responseError(response *http.Response, artifactID int64) error {
	var problem model.APIError
	if err := clients.DecodeJSON(response, &problem); err != nil {
		return clients.Error("Analyze", err)
	}
	if problem.ArtifactID < 0 || problem.SubmissionID < 0 || problem.ReportID < 0 ||
		(problem.SubmissionID != 0 && problem.ArtifactID == 0) ||
		(problem.ReportID != 0 && problem.SubmissionID == 0) ||
		(artifactID != 0 && problem.ArtifactID != 0 && problem.ArtifactID != artifactID) {
		return clients.Error("Analyze", fmt.Errorf("некорректные идентификаторы в ошибке"))
	}
	if response.StatusCode == http.StatusUnprocessableEntity ||
		response.StatusCode == http.StatusBadGateway || response.StatusCode == http.StatusGatewayTimeout {
		if artifactID == 0 || problem.ArtifactID != artifactID || problem.SubmissionID <= 0 || problem.ReportID <= 0 {
			return clients.Error("Analyze", fmt.Errorf("нет подтверждённых идентификаторов сдачи и отчёта"))
		}
	}
	problem.Status = response.StatusCode
	switch response.StatusCode {
	case http.StatusUnprocessableEntity:
		problem.Code = "artifact_not_found"
		problem.Message = "Артефакт не найден при анализе. Технический отчёт сохранён."
	case http.StatusBadGateway:
		if problem.Code != "store_unavailable" {
			problem.Code = "store_error"
		}
		problem.Message = "Analyze не смог получить файл из Store. Технический отчёт сохранён."
	case http.StatusGatewayTimeout:
		problem.Code = "store_timeout"
		problem.Message = "Истекло время получения файла из Store. Технический отчёт сохранён."
	case http.StatusServiceUnavailable:
		problem.Code = "service_unavailable"
		problem.Message = "Analyze временно недоступен."
	case http.StatusInternalServerError:
		problem.Status = http.StatusBadGateway
		problem.Code = "analyze_error"
		problem.Message = "Analyze вернул внутреннюю ошибку."
	default:
		return clients.Error("Analyze", fmt.Errorf("неожиданный HTTP-статус %d", response.StatusCode))
	}
	if artifactID == 0 {
		problem.ArtifactID, problem.SubmissionID, problem.ReportID = 0, 0, 0
	}
	return &problem
}
