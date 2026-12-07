package model

import "time"

const MaxArtifactSize = 10 * 1024 * 1024

type Artifact struct {
	ID        int64     `json:"artifact_id"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateSubmission struct {
	StudentID    int64 `json:"student_id"`
	AssignmentID int64 `json:"assignment_id"`
	ArtifactID   int64 `json:"artifact_id"`
}

type Submission struct {
	ID           int64     `json:"submission_id"`
	StudentID    int64     `json:"student_id"`
	AssignmentID int64     `json:"assignment_id"`
	ArtifactID   int64     `json:"artifact_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

type CheckResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type Checks struct {
	ZIPValid       CheckResult `json:"zip_valid"`
	NonemptyFile   CheckResult `json:"nonempty_file"`
	NonemptyGoFile CheckResult `json:"nonempty_go_file"`
}

type TechnicalError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Report struct {
	Submission
	ID        int64           `json:"report_id"`
	CreatedAt time.Time       `json:"created_at"`
	Status    string          `json:"status"`
	Success   *bool           `json:"success"`
	Checks    Checks          `json:"checks"`
	Error     *TechnicalError `json:"error"`
}

type SubmissionSummary struct {
	Submission
	Status   string `json:"status"`
	Success  *bool  `json:"success"`
	ReportID *int64 `json:"report_id"`
}

type SubmissionList struct {
	Items []SubmissionSummary `json:"items"`
}

type APIError struct {
	Status       int    `json:"-"`
	Code         string `json:"code"`
	Message      string `json:"message"`
	ArtifactID   int64  `json:"artifact_id,omitempty"`
	SubmissionID int64  `json:"submission_id,omitempty"`
	ReportID     int64  `json:"report_id,omitempty"`
}

func (e *APIError) Error() string {
	return e.Message
}
