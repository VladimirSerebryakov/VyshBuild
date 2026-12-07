CREATE TABLE submissions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    student_id BIGINT NOT NULL CHECK (student_id > 0),
    assignment_id BIGINT NOT NULL CHECK (assignment_id > 0),
    artifact_id BIGINT NOT NULL CHECK (artifact_id > 0),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX submissions_student_id_idx ON submissions (student_id);
CREATE INDEX submissions_assignment_id_idx ON submissions (assignment_id);

CREATE TABLE reports (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    submission_id BIGINT NOT NULL UNIQUE REFERENCES submissions (id),
    status TEXT NOT NULL CHECK (status IN ('passed', 'failed', 'error')),

    zip_valid_status TEXT NOT NULL CHECK (zip_valid_status IN ('passed', 'failed', 'skipped')),
    zip_valid_message TEXT NOT NULL,
    nonempty_file_status TEXT NOT NULL CHECK (nonempty_file_status IN ('passed', 'failed', 'skipped')),
    nonempty_file_message TEXT NOT NULL,
    nonempty_go_file_status TEXT NOT NULL CHECK (nonempty_go_file_status IN ('passed', 'failed', 'skipped')),
    nonempty_go_file_message TEXT NOT NULL,
    error_code TEXT CHECK (error_code IN (
        'artifact_not_found', 'store_unavailable', 'store_error', 'store_timeout'
    )),
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT reports_error_matches_status CHECK (
        (status = 'error' AND error_code IS NOT NULL AND error_message IS NOT NULL)
        OR
        (status IN ('passed', 'failed') AND error_code IS NULL AND error_message IS NULL)
    )
);
