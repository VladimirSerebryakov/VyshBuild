package service

import (
	"context"
	"errors"

	"homework3/internal/analyze/model"
)

type Repository interface {
	CreateSubmission(ctx context.Context, studentID, assignmentID, artifactID int64) (model.Submission, error)
	CreateReport(ctx context.Context, report model.Report) (model.Report, error)
	GetReport(ctx context.Context, id int64) (model.Report, error)
	ListByStudent(ctx context.Context, id int64) ([]model.SubmissionSummary, error)
	ListByAssignment(ctx context.Context, id int64) ([]model.SubmissionSummary, error)
}

type StoreClient interface {
	GetArtifact(ctx context.Context, id int64) ([]byte, error)
}

type Checker interface {
	Check(data []byte) (string, model.Checks)
}

type Service struct {
	Repository Repository
	Store      StoreClient
	Checker    Checker
}

func (s *Service) Create(ctx context.Context, studentID, assignmentID, artifactID int64) (model.Report, error) {
	report := model.Report{Submission: model.Submission{
		StudentID: studentID, AssignmentID: assignmentID, ArtifactID: artifactID,
	}}
	submission, err := s.Repository.CreateSubmission(ctx, studentID, assignmentID, artifactID)
	if err != nil {
		return report, err
	}
	report.Submission = submission

	data, err := s.Store.GetArtifact(ctx, artifactID)
	if err != nil {
		problem := &model.TechnicalError{Code: "store_error", Message: "Не удалось получить файл из Store."}
		errors.As(err, &problem)
		report.Status = model.Error
		report.Error = problem
		skipped := model.CheckResult{Status: model.Skipped, Message: "Проверка пропущена: файл не получен из Store."}
		report.Checks = model.Checks{ZIPValid: skipped, NonemptyFile: skipped, NonemptyGoFile: skipped}
	} else {
		report.Status, report.Checks = s.Checker.Check(data)
	}

	saved, err := s.Repository.CreateReport(ctx, report)
	if err != nil {
		// Сдача уже существует; наличие отчёта после ошибки записи не гарантируется.
		return report, err
	}
	return saved, nil
}

func (s *Service) GetReport(ctx context.Context, id int64) (model.Report, error) {
	return s.Repository.GetReport(ctx, id)
}

func (s *Service) ListByStudent(ctx context.Context, id int64) ([]model.SubmissionSummary, error) {
	return s.Repository.ListByStudent(ctx, id)
}

func (s *Service) ListByAssignment(ctx context.Context, id int64) ([]model.SubmissionSummary, error) {
	return s.Repository.ListByAssignment(ctx, id)
}
