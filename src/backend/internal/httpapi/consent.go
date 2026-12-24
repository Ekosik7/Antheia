package httpapi

import (
	"net/http"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/consent"
)

type consentHandler struct {
	repo consent.Repository
	now  func() time.Time
}

type consentInput struct {
	PhotoProcessing *bool `json:"photoProcessing"`
}

func (h consentHandler) get(w http.ResponseWriter, r *http.Request) {
	c, err := h.repo.Get(r.Context(), guestFrom(r))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h consentHandler) put(w http.ResponseWriter, r *http.Request) {
	var in consentInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.PhotoProcessing == nil {
		writeFieldErrors(w, map[string]string{"photoProcessing": "is required and must be true or false"})
		return
	}
	updated := h.now().UTC().Truncate(time.Second)
	c := consent.Consent{PhotoProcessing: *in.PhotoProcessing, UpdatedAt: &updated}
	if err := h.repo.Save(r.Context(), guestFrom(r), c); err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
