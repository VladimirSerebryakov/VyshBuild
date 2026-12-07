package filesystem

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"homework3/internal/store/model"
)

type Repository struct {
	Dir string
}

func (r *Repository) Save(id int64, data []byte) error {
	if len(data) > model.MaxArtifactSize {
		return model.ErrArtifactTooLarge
	}
	if err := os.MkdirAll(r.Dir, 0o750); err != nil {
		return fmt.Errorf("создать каталог артефактов: %w", err)
	}

	filename := r.path(id)
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return fmt.Errorf("создать файл артефакта: %w", err)
	}

	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return errors.Join(fmt.Errorf("записать артефакт: %w", err), os.Remove(filename))
	}
	return nil
}

func (r *Repository) Read(id int64) ([]byte, error) {
	file, err := os.Open(r.path(id))
	if err != nil {
		return nil, fmt.Errorf("прочитать файл артефакта: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, model.MaxArtifactSize+1))
	if err != nil {
		return nil, fmt.Errorf("прочитать файл артефакта: %w", err)
	}
	if len(data) > model.MaxArtifactSize {
		return nil, fmt.Errorf("сохранённый файл артефакта %d превышает 10 МиБ", id)
	}
	return data, nil
}

func (r *Repository) path(id int64) string {
	return filepath.Join(r.Dir, strconv.FormatInt(id, 10)+".zip")
}
