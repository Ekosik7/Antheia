package httpapi

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/closet"
	"github.com/Ekosik7/Antheia/backend/internal/consent"
	"github.com/Ekosik7/Antheia/backend/internal/guests"
	"github.com/Ekosik7/Antheia/backend/internal/palette"
	"github.com/Ekosik7/Antheia/backend/internal/photos"
	"github.com/Ekosik7/Antheia/backend/internal/preferences"
)

type Dependencies struct {
	Guests      guests.Registry
	Preferences preferences.Repository
	Closet      closet.Repository
	Consent     consent.Repository
	Photos      photos.Repository
	Palette     palette.Estimator
}

func NewRouter(deps Dependencies) http.Handler {
	guestAPI := guestHandler{reg: deps.Guests}
	styleDNA := styleDNAHandler{repo: deps.Preferences}
	closetItems := closetHandler{repo: deps.Closet}
	photoConsent := consentHandler{repo: deps.Consent, now: time.Now}
	photoUploads := photoHandler{repo: deps.Photos, consent: deps.Consent, palette: deps.Palette, now: time.Now}
	guestOnly := func(h http.Handler) http.Handler { return requireGuest(deps.Guests, h) }

	mux := http.NewServeMux()
	mux.Handle("/health", methods{http.MethodGet: handleHealth})
	mux.Handle("/api/v1/guests", methods{http.MethodPost: guestAPI.create})
	mux.Handle("/api/v1/style-dna", guestOnly(methods{
		http.MethodGet: styleDNA.get,
		http.MethodPut: styleDNA.put,
	}))
	mux.Handle("/api/v1/closet/items", guestOnly(methods{
		http.MethodGet:  closetItems.list,
		http.MethodPost: closetItems.create,
	}))
	mux.Handle("/api/v1/closet/items/{id}", guestOnly(methods{
		http.MethodGet:    closetItems.get,
		http.MethodPut:    closetItems.update,
		http.MethodDelete: closetItems.remove,
	}))
	mux.Handle("/api/v1/photo-consent", guestOnly(methods{
		http.MethodGet: photoConsent.get,
		http.MethodPut: photoConsent.put,
	}))
	mux.Handle("/api/v1/photos", guestOnly(methods{
		http.MethodGet:  photoUploads.list,
		http.MethodPost: photoUploads.upload,
	}))
	mux.Handle("/api/v1/photos/{id}", guestOnly(methods{
		http.MethodGet:    photoUploads.get,
		http.MethodDelete: photoUploads.remove,
	}))
	mux.Handle("/api/v1/photos/{id}/palette-estimate", guestOnly(methods{
		http.MethodPost: photoUploads.estimatePalette,
	}))
	mux.HandleFunc("/", handleNotFound)
	return withSecurity(mux, func(r *http.Request) string {
		_, pattern := mux.Handler(r)
		return pattern
	})
}

type methods map[string]http.HandlerFunc

func (m methods) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h, ok := m[r.Method]; ok {
		h(w, r)
		return
	}
	allowed := make([]string, 0, len(m))
	for method := range m {
		allowed = append(allowed, method)
	}
	sort.Strings(allowed)
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "route not found")
}
