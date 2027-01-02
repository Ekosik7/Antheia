package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ekosik7/Antheia/backend/internal/closet"
	"github.com/Ekosik7/Antheia/backend/internal/consent"
	"github.com/Ekosik7/Antheia/backend/internal/guests"
	"github.com/Ekosik7/Antheia/backend/internal/photos"
	"github.com/Ekosik7/Antheia/backend/internal/preferences"
)

const (
	guestA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	guestB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func testDeps() Dependencies {
	reg := guests.NewMemoryRegistry(guests.DefaultMaxGuests)
	reg.Add(guestA)
	reg.Add(guestB)
	return Dependencies{
		Guests:      reg,
		Preferences: preferences.NewMemoryRepository(),
		Closet:      closet.NewMemoryRepository(),
		Consent:     consent.NewMemoryRepository(),
		Photos:      photos.NewMemoryRepository(photos.DefaultMaxTotalBytes),
	}
}

func newTestRouter() http.Handler {
	return NewRouter(testDeps())
}

func serve(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) ErrorDetail {
	t.Helper()
	var body ErrorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("response is not the JSON error format: %v", err)
	}
	return body.Error
}

func TestHealthReturnsOK(t *testing.T) {
	rec := serve(t, http.MethodGet, "/health")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status field = %q, want %q", body["status"], "ok")
	}
}

func TestHealthRejectsOtherMethods(t *testing.T) {
	rec := serve(t, http.MethodPost, "/health")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
		t.Fatalf("Allow = %q, want %q", allow, http.MethodGet)
	}
	if got := decodeError(t, rec); got.Code != "method_not_allowed" {
		t.Fatalf("error code = %q, want method_not_allowed", got.Code)
	}
}

func TestUnknownRouteReturnsJSONError(t *testing.T) {
	rec := serve(t, http.MethodGet, "/does-not-exist")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	got := decodeError(t, rec)
	if got.Code != "not_found" || got.Message == "" {
		t.Fatalf("error = %+v, want code not_found with a message", got)
	}
}
