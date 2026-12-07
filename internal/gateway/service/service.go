package service

import (
	"context"
	"errors"

	"homework3/internal/gateway/model"
)

type StoreClient interface {
	Create(ctx context.Context, data []byte) (model.Artifact, error)
}

type AnalyzeClient interface {
	Create(ctx context.Context, request model.CreateSubmission) (model.Report, error)
	GetReport(ctx context.Context, id int64) (model.Report, error)
	ListByStudent(ctx context.Context, id int64) (model.SubmissionList, error)
	ListByAssignment(ctx context.Context, id int64) (model.SubmissionList, error)
}

type Service struct {
	Store   StoreClient
	Analyze AnalyzeClient
}

func (s *Service) Create(ctx context.Context, studentID, assignmentID int64, data []byte) (model.Report, error) {
	artifact, err := s.Store.Create(ctx, data)
	if err != nil {
		return model.Report{}, err
	}
	report, err := s.Analyze.Create(ctx, model.CreateSubmission{
		StudentID: studentID, AssignmentID: assignmentID, ArtifactID: artifact.ID,
	})
	if err != nil {
		var problem *model.APIError
		if errors.As(err, &problem) {
			response := *problem
			response.ArtifactID = artifact.ID
			response.Message = "Загрузка сохранена в Store. " + response.Message
			return model.Report{}, &response
		}
		return model.Report{}, &model.APIError{
			Status: 500, Code: "internal_error", ArtifactID: artifact.ID,
			Message: "Загрузка сохранена в Store, но получить результат анализа не удалось.",
		}
	}
	return report, nil
}

func (s *Service) GetReport(ctx context.Context, id int64) (model.Report, error) {
	return s.Analyze.GetReport(ctx, id)
}

func (s *Service) ListByStudent(ctx context.Context, id int64) (model.SubmissionList, error) {
	return s.Analyze.ListByStudent(ctx, id)
}

func (s *Service) ListByAssignment(ctx context.Context, id int64) (model.SubmissionList, error) {
	return s.Analyze.ListByAssignment(ctx, id)
}
