package httpapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"

	"github.com/Ekosik7/Antheia/backend/internal/guests"
)

const guestHeader = "X-Guest-ID"

var guestIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

type guestKey struct{}

func requireGuest(reg guests.Registry, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(guestHeader)
		if id == "" {
			writeError(w, http.StatusUnauthorized, "missing_guest_id", "X-Guest-ID header is required")
			return
		}
		if !guestIDPattern.MatchString(id) {
			writeInvalidGuest(w)
			return
		}
		known, err := reg.Exists(r.Context(), id)
		if err != nil {
			writeInternalError(w, err)
			return
		}
		if !known {
			writeInvalidGuest(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), guestKey{}, id)))
	})
}

func guestFrom(r *http.Request) string {
	id, _ := r.Context().Value(guestKey{}).(string)
	return id
}

func writeInvalidGuest(w http.ResponseWriter) {
	writeError(w, http.StatusUnauthorized, "invalid_guest_id", "X-Guest-ID is not a valid guest session")
}

type guestHandler struct {
	reg guests.Registry
}

func (h guestHandler) create(w http.ResponseWriter, r *http.Request) {
	id, err := h.reg.Create(r.Context())
	if errors.Is(err, guests.ErrLimitReached) {
		writeError(w, http.StatusServiceUnavailable, "guest_limit_reached", "cannot create a guest session right now")
		return
	}
	if err != nil {
		writeInternalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"guestId": id})
}
