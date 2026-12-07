package service

import (
	"context"
	"errors"
	"fmt"
	"log"

	"homework3/internal/store/model"

	"github.com/jackc/pgx/v5"
)

type MetadataRepository interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Create(ctx context.Context, tx pgx.Tx, sizeBytes int64) (model.Artifact, error)
	Commit(ctx context.Context, tx pgx.Tx) error
	GetByID(ctx context.Context, id int64) (model.Artifact, error)
}

type FileRepository interface {
	Save(id int64, data []byte) error
	Read(id int64) ([]byte, error)
}

type Service struct {
	Metadata MetadataRepository
	Files    FileRepository
}

func (s *Service) Create(ctx context.Context, data []byte) (model.Artifact, error) {
	if len(data) > model.MaxArtifactSize {
		return model.Artifact{}, model.ErrArtifactTooLarge
	}

	tx, err := s.Metadata.Begin(ctx)
	if err != nil {
		return model.Artifact{}, fmt.Errorf("начать сохранение артефакта: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("откат транзакции Store: %v", err)
		}
	}()

	artifact, err := s.Metadata.Create(ctx, tx, int64(len(data)))
	if err != nil {
		return model.Artifact{}, err
	}
	if err := s.Files.Save(artifact.ID, data); err != nil {
		return model.Artifact{}, err
	}
	if err := s.Metadata.Commit(ctx, tx); err != nil {
		// Ответ Commit мог потеряться после сохранения метаданных: файл оставляем.
		return model.Artifact{}, fmt.Errorf("подтвердить сохранение артефакта: %w", err)
	}
	return artifact, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (model.Artifact, []byte, error) {
	artifact, err := s.Metadata.GetByID(ctx, id)
	if err != nil {
		return model.Artifact{}, nil, err
	}
	data, err := s.Files.Read(id)
	if err != nil {
		return model.Artifact{}, nil, err
	}
	if int64(len(data)) != artifact.SizeBytes {
		return model.Artifact{}, nil, fmt.Errorf("размер файла артефакта %d не совпадает с метаданными", id)
	}
	if err := ctx.Err(); err != nil {
		return model.Artifact{}, nil, err
	}
	return artifact, data, nil
}
