package model

import (
	"errors"
	"time"
)

const (
	Processing = "processing"
	Passed     = "passed"
	Failed     = "failed"
	Error      = "error"
	Skipped    = "skipped"
)

var (
	ErrReportNotFound = errors.New("отчёт не найден")
	ErrUnavailable    = errors.New("сервис анализа временно недоступен")
)

type Submission struct {
	ID           int64
	StudentID    int64
	AssignmentID int64
	ArtifactID   int64
	SubmittedAt  time.Time
}

type CheckResult struct {
	Status  string
	Message string
}

type Checks struct {
	ZIPValid       CheckResult
	NonemptyFile   CheckResult
	NonemptyGoFile CheckResult
}

type TechnicalError struct {
	Code    string
	Message string
}

func (e *TechnicalError) Error() string {
	return e.Message
}

type Report struct {
	ID         int64
	Submission Submission
	Status     string
	Checks     Checks
	Error      *TechnicalError
	CreatedAt  time.Time
}

type SubmissionSummary struct {
	Submission Submission
	Status     string
	ReportID   *int64
}
