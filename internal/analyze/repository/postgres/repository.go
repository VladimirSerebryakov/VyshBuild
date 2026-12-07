package postgres

import (
	"context"
	"errors"
	"fmt"

	"homework3/internal/analyze/model"

	"github.com/jackc/pgx/v5"
)

type Database interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type Repository struct {
	DB Database
}

func (r *Repository) CreateSubmission(ctx context.Context, studentID, assignmentID, artifactID int64) (model.Submission, error) {
	var submission model.Submission
	err := r.DB.QueryRow(ctx, `
		INSERT INTO submissions (student_id, assignment_id, artifact_id)
		VALUES ($1, $2, $3)
		RETURNING id, student_id, assignment_id, artifact_id, submitted_at
	`, studentID, assignmentID, artifactID).Scan(
		&submission.ID, &submission.StudentID, &submission.AssignmentID,
		&submission.ArtifactID, &submission.SubmittedAt,
	)
	if err != nil {
		return model.Submission{}, repositoryError("зарегистрировать сдачу", err)
	}
	return submission, nil
}

func (r *Repository) CreateReport(ctx context.Context, report model.Report) (model.Report, error) {
	var errorCode, errorMessage any
	if report.Error != nil {
		errorCode = report.Error.Code
		errorMessage = report.Error.Message
	}
	err := r.DB.QueryRow(ctx, `
		INSERT INTO reports (
			submission_id, status, zip_valid_status, zip_valid_message,
			nonempty_file_status, nonempty_file_message,
			nonempty_go_file_status, nonempty_go_file_message,
			error_code, error_message
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at
	`, report.Submission.ID, report.Status,
		report.Checks.ZIPValid.Status, report.Checks.ZIPValid.Message,
		report.Checks.NonemptyFile.Status, report.Checks.NonemptyFile.Message,
		report.Checks.NonemptyGoFile.Status, report.Checks.NonemptyGoFile.Message,
		errorCode, errorMessage,
	).Scan(&report.ID, &report.CreatedAt)
	if err != nil {
		return model.Report{}, repositoryError(fmt.Sprintf("сохранить отчёт сдачи %d", report.Submission.ID), err)
	}
	return report, nil
}

func (r *Repository) GetReport(ctx context.Context, id int64) (model.Report, error) {
	var report model.Report
	var errorCode, errorMessage string
	err := r.DB.QueryRow(ctx, `
		SELECT s.id, s.student_id, s.assignment_id, s.artifact_id, s.submitted_at,
			r.id, r.status, r.zip_valid_status, r.zip_valid_message,
			r.nonempty_file_status, r.nonempty_file_message,
			r.nonempty_go_file_status, r.nonempty_go_file_message,
			COALESCE(r.error_code, ''), COALESCE(r.error_message, ''), r.created_at
		FROM reports r
		JOIN submissions s ON s.id = r.submission_id
		WHERE r.id = $1
	`, id).Scan(
		&report.Submission.ID, &report.Submission.StudentID, &report.Submission.AssignmentID,
		&report.Submission.ArtifactID, &report.Submission.SubmittedAt,
		&report.ID, &report.Status, &report.Checks.ZIPValid.Status, &report.Checks.ZIPValid.Message,
		&report.Checks.NonemptyFile.Status, &report.Checks.NonemptyFile.Message,
		&report.Checks.NonemptyGoFile.Status, &report.Checks.NonemptyGoFile.Message,
		&errorCode, &errorMessage, &report.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Report{}, model.ErrReportNotFound
	}
	if err != nil {
		return model.Report{}, repositoryError("получить отчёт", err)
	}
	if errorCode != "" {
		report.Error = &model.TechnicalError{Code: errorCode, Message: errorMessage}
	}
	return report, nil
}

func (r *Repository) ListByStudent(ctx context.Context, id int64) ([]model.SubmissionSummary, error) {
	return r.list(ctx, "s.student_id", id)
}

func (r *Repository) ListByAssignment(ctx context.Context, id int64) ([]model.SubmissionSummary, error) {
	return r.list(ctx, "s.assignment_id", id)
}

func (r *Repository) list(ctx context.Context, column string, id int64) ([]model.SubmissionSummary, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT s.id, s.student_id, s.assignment_id, s.artifact_id, s.submitted_at,
			COALESCE(r.status, $2), r.id
		FROM submissions s
		LEFT JOIN reports r ON r.submission_id = s.id
		WHERE `+column+` = $1`, id, model.Processing)
	if err != nil {
		return nil, repositoryError("получить список сдач", err)
	}
	defer rows.Close()

	items := make([]model.SubmissionSummary, 0)
	for rows.Next() {
		var item model.SubmissionSummary
		if err := rows.Scan(
			&item.Submission.ID, &item.Submission.StudentID, &item.Submission.AssignmentID,
			&item.Submission.ArtifactID, &item.Submission.SubmittedAt, &item.Status, &item.ReportID,
		); err != nil {
			return nil, repositoryError("прочитать сдачу", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, repositoryError("прочитать список сдач", err)
	}
	return items, nil
}
