package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/Ekosik7/Antheia/backend/internal/preferences"
)

type styleDNAHandler struct {
	repo preferences.Repository
}

func (h styleDNAHandler) get(w http.ResponseWriter, r *http.Request) {
	owner, ok := requireGuest(w, r)
	if !ok {
		return
	}
	p, found, err := h.repo.Get(r.Context(), owner)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !found {
		p = preferences.Profile{}
	}
	writeJSON(w, http.StatusOK, p.Normalize())
}

func (h styleDNAHandler) put(w http.ResponseWriter, r *http.Request) {
	owner, ok := requireGuest(w, r)
	if !ok {
		return
	}
	var in preferences.Profile
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	p := in.Normalize()
	if errs := preferences.Validate(p); len(errs) > 0 {
		writeFieldErrors(w, errs)
		return
	}
	if err := h.repo.Save(r.Context(), owner, p); err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
