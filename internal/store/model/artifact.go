package model

import (
	"errors"
	"time"
)

const MaxArtifactSize = 10 * 1024 * 1024

var (
	ErrArtifactNotFound = errors.New("артефакт не найден")
	ErrArtifactTooLarge = errors.New("размер файла превышает 10 МиБ")
	ErrUnavailable      = errors.New("хранилище артефактов временно недоступно")
)

type Artifact struct {
	ID        int64
	SizeBytes int64
	CreatedAt time.Time
}
