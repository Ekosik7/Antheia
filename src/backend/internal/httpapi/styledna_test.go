package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ekosik7/Antheia/backend/internal/preferences"
)

func call(t *testing.T, h http.Handler, method, guest, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/api/v1/style-dna", strings.NewReader(body))
	if guest != "" {
		req.Header.Set(guestHeader, guest)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeProfile(t *testing.T, rec *httptest.ResponseRecorder) preferences.Profile {
	t.Helper()
	var p preferences.Profile
	if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
		t.Fatalf("decode profile: %v", err)
	}
	return p
}

func TestStyleDNARequiresGuestID(t *testing.T) {
	h := newTestRouter()

	rec := call(t, h, http.MethodGet, "", "")
	if rec.Code != http.StatusUnauthorized || decodeError(t, rec).Code != "missing_guest_id" {
		t.Fatalf("missing guest: status=%d", rec.Code)
	}

	for _, id := range []string{"bad id!", "guest-aaaa-1111", "cccccccccccccccccccccccccccccccc"} {
		rec = call(t, h, http.MethodGet, id, "")
		if rec.Code != http.StatusUnauthorized || decodeError(t, rec).Code != "invalid_guest_id" {
			t.Fatalf("guest %q: status=%d", id, rec.Code)
		}
	}
}

func TestStyleDNAGetReturnsEmptyProfileForNewGuest(t *testing.T) {
	rec := call(t, newTestRouter(), http.MethodGet, guestA, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"styles":[]`) {
		t.Fatalf("unset lists must be empty arrays, got %s", rec.Body.String())
	}
}

func TestStyleDNAPutThenGetReturnsRevisedValues(t *testing.T) {
	h := newTestRouter()

	first := `{"styles":["Casual"],"preferredColors":["navy"],"dislikedColors":["orange"],"sizes":{"top":"M","shoes":"42"},"region":"KZ"}`
	if rec := call(t, h, http.MethodPut, guestA, first); rec.Code != http.StatusOK {
		t.Fatalf("first put: status=%d body=%s", rec.Code, rec.Body.String())
	}

	second := `{"styles":["minimal"],"dislikedColors":["pink"],"region":"KZ"}`
	if rec := call(t, h, http.MethodPut, guestA, second); rec.Code != http.StatusOK {
		t.Fatalf("second put: status=%d body=%s", rec.Code, rec.Body.String())
	}

	got := decodeProfile(t, call(t, h, http.MethodGet, guestA, ""))
	if len(got.Styles) != 1 || got.Styles[0] != "minimal" {
		t.Fatalf("styles = %v, want [minimal]", got.Styles)
	}
	if len(got.PreferredColors) != 0 || got.DislikedColors[0] != "pink" || got.Sizes.Top != "" {
		t.Fatalf("PUT must replace the whole profile, got %+v", got)
	}
}

func TestStyleDNAPutRejectsInvalidJSON(t *testing.T) {
	rec := call(t, newTestRouter(), http.MethodPut, guestA, `{"styles":`)

	if rec.Code != http.StatusBadRequest || decodeError(t, rec).Code != "invalid_json" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestStyleDNAPutReturnsFieldErrors(t *testing.T) {
	h := newTestRouter()
	body := `{"preferredColors":["black"],"dislikedColors":["BLACK"]}`

	rec := call(t, h, http.MethodPut, guestA, body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	e := decodeError(t, rec)
	if e.Code != "validation_failed" || e.Fields["dislikedColors"] == "" {
		t.Fatalf("error = %+v, want field error on dislikedColors", e)
	}

	got := decodeProfile(t, call(t, h, http.MethodGet, guestA, ""))
	if len(got.PreferredColors) != 0 {
		t.Fatalf("invalid profile must not be saved, got %+v", got)
	}
}

func TestStyleDNAGuestsDoNotSeeEachOther(t *testing.T) {
	h := newTestRouter()
	call(t, h, http.MethodPut, guestA, `{"styles":["casual"]}`)

	got := decodeProfile(t, call(t, h, http.MethodGet, guestB, ""))
	if len(got.Styles) != 0 {
		t.Fatalf("guest B sees guest A data: %+v", got)
	}
}

func TestStyleDNARejectsOtherMethods(t *testing.T) {
	rec := call(t, newTestRouter(), http.MethodDelete, guestA, "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, PUT" {
		t.Fatalf("Allow = %q, want %q", allow, "GET, PUT")
	}
}
