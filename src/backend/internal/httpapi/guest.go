package httpapi

import (
	"net/http"
	"regexp"
)

const guestHeader = "X-Guest-ID"

var guestIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

func requireGuest(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.Header.Get(guestHeader)
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing_guest_id", "X-Guest-ID header is required")
		return "", false
	}
	if !guestIDPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, "invalid_guest_id", "X-Guest-ID header has an invalid format")
		return "", false
	}
	return id, true
}
