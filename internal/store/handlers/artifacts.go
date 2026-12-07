package handlers

import (
	"context"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"time"

	"homework3/internal/store/model"
)

type Service interface {
	Create(ctx context.Context, data []byte) (model.Artifact, error)
	GetByID(ctx context.Context, id int64) (model.Artifact, []byte, error)
}

type Handler struct {
	Service        Service
	RequestTimeout time.Duration
}

type artifactResponse struct {
	ArtifactID int64     `json:"artifact_id"`
	SizeBytes  int64     `json:"size_bytes"`
	CreatedAt  time.Time `json:"created_at"`
}

func (h *Handler) CreateArtifact(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/octet-stream" {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Ожидается Content-Type application/octet-stream.")
		return
	}
	if r.ContentLength > model.MaxArtifactSize {
		writeError(w, http.StatusRequestEntityTooLarge, "artifact_too_large", model.ErrArtifactTooLarge.Error())
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, model.MaxArtifactSize)
	defer r.Body.Close()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			writeError(w, http.StatusRequestEntityTooLarge, "artifact_too_large", model.ErrArtifactTooLarge.Error())
		} else {
			writeError(w, http.StatusBadRequest, "invalid_request", "Не удалось прочитать тело запроса.")
		}
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.RequestTimeout)
	defer cancel()
	artifact, err := h.Service.Create(ctx, data)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Location", "/artifacts/"+strconv.FormatInt(artifact.ID, 10))
	writeJSON(w, http.StatusCreated, artifactResponse{
		ArtifactID: artifact.ID,
		SizeBytes:  artifact.SizeBytes,
		CreatedAt:  artifact.CreatedAt.UTC(),
	})
}

func (h *Handler) GetArtifact(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("artifact_id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_artifact_id", "artifact_id должен быть положительным целым числом в диапазоне int64.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.RequestTimeout)
	defer cancel()
	artifact, data, err := h.Service.GetByID(ctx, id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(artifact.SizeBytes, 10))
	if _, err := w.Write(data); err != nil {
		log.Printf("отправить артефакт %d: %v", id, err)
	}
}
