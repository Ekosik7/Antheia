package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/consent"
	"github.com/Ekosik7/Antheia/backend/internal/palette"
	"github.com/Ekosik7/Antheia/backend/internal/photos"
)

type photoHandler struct {
	repo    photos.Repository
	consent consent.Repository
	palette palette.Estimator
	now     func() time.Time
}

type paletteEstimateResponse struct {
	PhotoID  string           `json:"photoId"`
	Estimate palette.Estimate `json:"estimate"`
}

func (h photoHandler) hasConsent(w http.ResponseWriter, r *http.Request, action string) bool {
	c, err := h.consent.Get(r.Context(), guestFrom(r))
	if err != nil {
		writeInternalError(w, err)
		return false
	}
	if !c.PhotoProcessing {
		writeError(w, http.StatusForbidden, "consent_required", "photo processing consent is required before "+action)
		return false
	}
	return true
}

func (h photoHandler) upload(w http.ResponseWriter, r *http.Request) {
	owner := guestFrom(r)
	if !h.hasConsent(w, r, "upload") {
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

func (h photoHandler) estimatePalette(w http.ResponseWriter, r *http.Request) {
	if !h.hasConsent(w, r, "analysis") {
		return
	}
	p, found, err := h.repo.Get(r.Context(), guestFrom(r), r.PathValue("id"))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !found {
		writePhotoNotFound(w)
		return
	}
	if h.palette == nil {
		writePaletteUnavailable(w)
		return
	}

	est, err := h.palette.Estimate(r.Context(), palette.Image{Format: p.Format, Data: p.Data})
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, paletteEstimateResponse{PhotoID: p.ID, Estimate: est})
	case errors.Is(err, palette.ErrUnavailable), errors.Is(err, palette.ErrNotConfigured):
		writePaletteUnavailable(w)
	case errors.Is(err, palette.ErrServiceFailed), errors.Is(err, palette.ErrBadResponse):
		log.Printf("httpapi: palette estimate failed: %v", err)
		writeError(w, http.StatusBadGateway, "palette_failed", "photo analysis failed, the manual flow still works")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		writePaletteUnavailable(w)
	default:
		writeInternalError(w, err)
	}
}

func writePaletteUnavailable(w http.ResponseWriter) {
	writeError(w, http.StatusServiceUnavailable, "palette_unavailable", "photo analysis is unavailable right now, the manual flow still works")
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
