package httpapi

import (
	"net/http"

	"github.com/Ekosik7/Antheia/backend/internal/closet"
)

type closetHandler struct {
	repo closet.Repository
}

func (h closetHandler) list(w http.ResponseWriter, r *http.Request) {
	owner, ok := requireGuest(w, r)
	if !ok {
		return
	}
	items, err := h.repo.List(r.Context(), owner)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]closet.Item{"items": items})
}

func (h closetHandler) create(w http.ResponseWriter, r *http.Request) {
	owner, ok := requireGuest(w, r)
	if !ok {
		return
	}
	it, ok := readItem(w, r)
	if !ok {
		return
	}
	created, err := h.repo.Create(r.Context(), owner, it)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h closetHandler) get(w http.ResponseWriter, r *http.Request) {
	owner, ok := requireGuest(w, r)
	if !ok {
		return
	}
	it, found, err := h.repo.Get(r.Context(), owner, r.PathValue("id"))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !found {
		writeItemNotFound(w)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (h closetHandler) update(w http.ResponseWriter, r *http.Request) {
	owner, ok := requireGuest(w, r)
	if !ok {
		return
	}
	it, ok := readItem(w, r)
	if !ok {
		return
	}
	it.ID = r.PathValue("id")
	found, err := h.repo.Update(r.Context(), owner, it)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !found {
		writeItemNotFound(w)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (h closetHandler) remove(w http.ResponseWriter, r *http.Request) {
	owner, ok := requireGuest(w, r)
	if !ok {
		return
	}
	found, err := h.repo.Delete(r.Context(), owner, r.PathValue("id"))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if !found {
		writeItemNotFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readItem(w http.ResponseWriter, r *http.Request) (closet.Item, bool) {
	var in closet.Item
	if !decodeJSON(w, r, &in) {
		return closet.Item{}, false
	}
	it := in.Normalize()
	it.ID = ""
	if errs := closet.Validate(it); len(errs) > 0 {
		writeFieldErrors(w, errs)
		return closet.Item{}, false
	}
	return it, true
}

func writeItemNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "item_not_found", "closet item not found")
}
