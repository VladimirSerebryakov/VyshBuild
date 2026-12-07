package postgres

import (
	"context"
	"errors"

	"homework3/internal/store/model"

	"github.com/jackc/pgx/v5"
)

type Database interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Repository struct {
	DB Database
}

func (r *Repository) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, repositoryError("начать транзакцию", err)
	}
	return tx, nil
}

func (r *Repository) Create(ctx context.Context, tx pgx.Tx, sizeBytes int64) (model.Artifact, error) {
	var artifact model.Artifact
	err := tx.QueryRow(ctx, `
		INSERT INTO artifacts (size_bytes)
		VALUES ($1)
		RETURNING id, size_bytes, created_at
	`, sizeBytes).Scan(&artifact.ID, &artifact.SizeBytes, &artifact.CreatedAt)
	if err != nil {
		return model.Artifact{}, repositoryError("сохранить метаданные артефакта", err)
	}
	return artifact, nil
}

func (r *Repository) Commit(ctx context.Context, tx pgx.Tx) error {
	if err := tx.Commit(ctx); err != nil {
		return repositoryError("завершить транзакцию", err)
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (model.Artifact, error) {
	var artifact model.Artifact
	err := r.DB.QueryRow(ctx, `
		SELECT id, size_bytes, created_at
		FROM artifacts
		WHERE id = $1
	`, id).Scan(&artifact.ID, &artifact.SizeBytes, &artifact.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Artifact{}, model.ErrArtifactNotFound
	}
	if err != nil {
		return model.Artifact{}, repositoryError("получить метаданные артефакта", err)
	}
	return artifact, nil
}
