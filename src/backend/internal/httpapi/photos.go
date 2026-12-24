package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/consent"
	"github.com/Ekosik7/Antheia/backend/internal/photos"
)

type photoHandler struct {
	repo    photos.Repository
	consent consent.Repository
	now     func() time.Time
}

func (h photoHandler) upload(w http.ResponseWriter, r *http.Request) {
	owner := guestFrom(r)

	c, err := h.consent.Get(r.Context(), owner)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !c.PhotoProcessing {
		writeError(w, http.StatusForbidden, "consent_required", "photo processing consent is required before upload")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, photos.MaxFileSize+1)
	data, info, err := photos.Load(r.Body)
	if err != nil {
		writePhotoError(w, err)
		return
	}

	created, err := h.repo.Create(r.Context(), owner, photos.Photo{
		Format:    info.Format,
		Width:     info.Width,
		Height:    info.Height,
		CreatedAt: h.now().UTC().Truncate(time.Second),
		Data:      data,
	})
	switch {
	case errors.Is(err, photos.ErrOwnerLimit):
		writeError(w, http.StatusConflict, "photo_limit_reached", "photo limit reached, delete a photo first")
	case errors.Is(err, photos.ErrStorageFull):
		writeError(w, http.StatusServiceUnavailable, "storage_full", "photo storage is temporarily full")
	case err != nil:
		writeInternalError(w, err)
	default:
		writeJSON(w, http.StatusCreated, created)
	}
}

func (h photoHandler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.List(r.Context(), guestFrom(r))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]photos.Photo{"photos": list})
}

func (h photoHandler) get(w http.ResponseWriter, r *http.Request) {
	p, found, err := h.repo.Get(r.Context(), guestFrom(r), r.PathValue("id"))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !found {
		writePhotoNotFound(w)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h photoHandler) remove(w http.ResponseWriter, r *http.Request) {
	deleted, err := h.repo.Delete(r.Context(), guestFrom(r), r.PathValue("id"))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !deleted {
		writePhotoNotFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writePhotoNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "photo_not_found", "photo not found")
}

func writePhotoError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, photos.ErrFileTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "file_too_large", "photo must be at most 3 MB")
	case errors.Is(err, photos.ErrUnsupportedType):
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_type", "photo must be JPEG or PNG")
	case errors.Is(err, photos.ErrDimensionsTooLarge):
		writeError(w, http.StatusBadRequest, "dimensions_too_large", "photo width and height must be at most 6000 pixels")
	case errors.Is(err, photos.ErrCorruptImage):
		writeError(w, http.StatusBadRequest, "corrupt_image", "photo cannot be decoded")
	default:
		writeError(w, http.StatusBadRequest, "body_read_failed", "could not read request body")
	}
}
