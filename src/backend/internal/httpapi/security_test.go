package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ekosik7/Antheia/backend/internal/guests"
)

func TestCreateGuestIssuesUsableID(t *testing.T) {
	h := newTestRouter()

	rec := send(t, h, http.MethodPost, "/api/v1/guests", "", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	id := body["guestId"]
	if !guestIDPattern.MatchString(id) {
		t.Fatalf("guestId %q has unexpected format", id)
	}

	if rec := send(t, h, http.MethodGet, "/api/v1/style-dna", id, ""); rec.Code != http.StatusOK {
		t.Fatalf("issued guest cannot use API: status=%d", rec.Code)
	}
	if rec := send(t, h, http.MethodGet, "/api/v1/guests", "", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/v1/guests: status=%d, want 405", rec.Code)
	}
}

func TestClosetRejectsUnregisteredGuest(t *testing.T) {
	rec := send(t, newTestRouter(), http.MethodGet, itemsPath, "cccccccccccccccccccccccccccccccc", "")

	if rec.Code != http.StatusUnauthorized || decodeError(t, rec).Code != "invalid_guest_id" {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestDecodeRejectsUnsafeBodies(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"unknown field", `{"category":"top","colors":["red"],"isAdmin":true}`, http.StatusBadRequest, "unknown_field"},
		{"two objects", `{"category":"top","colors":["red"]}{"category":"top","colors":["red"]}`, http.StatusBadRequest, "invalid_json"},
		{"trailing garbage", `{"category":"top","colors":["red"]} xyz`, http.StatusBadRequest, "invalid_json"},
		{"too large", `{"category":"top","colors":["` + strings.Repeat("r", maxBodyBytes) + `"]}`, http.StatusRequestEntityTooLarge, "body_too_large"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestRouter()
			rec := send(t, h, http.MethodPost, itemsPath, guestA, tc.body)
			if rec.Code != tc.status || decodeError(t, rec).Code != tc.code {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			if items := decodeItems(t, send(t, h, http.MethodGet, itemsPath, guestA, "")); len(items) != 0 {
				t.Fatalf("rejected body was saved: %+v", items)
			}
		})
	}
}

func TestDecodeAcceptsTrailingWhitespace(t *testing.T) {
	rec := send(t, newTestRouter(), http.MethodPost, itemsPath, guestA, "{\"category\":\"top\",\"colors\":[\"red\"]}\n  ")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestClosetReturnsConflictWhenFull(t *testing.T) {
	h := newTestRouter()
	body := `{"category":"top","colors":["red"]}`
	for i := 0; i < 200; i++ {
		if rec := send(t, h, http.MethodPost, itemsPath, guestA, body); rec.Code != http.StatusCreated {
			t.Fatalf("create %d: status=%d", i, rec.Code)
		}
	}

	rec := send(t, h, http.MethodPost, itemsPath, guestA, body)
	if rec.Code != http.StatusConflict || decodeError(t, rec).Code != "closet_full" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Cache-Control":          "no-store",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	}
	h := newTestRouter()
	cases := []struct{ method, path, guest string }{
		{http.MethodGet, "/health", ""},
		{http.MethodGet, "/missing", ""},
		{http.MethodGet, itemsPath, ""},
		{http.MethodPost, "/health", ""},
		{http.MethodGet, photosPath, guestA},
	}
	for _, tc := range cases {
		rec := send(t, h, tc.method, tc.path, tc.guest, "")
		for name, value := range want {
			if got := rec.Header().Get(name); got != value {
				t.Fatalf("%s %s (status %d): %s = %q, want %q", tc.method, tc.path, rec.Code, name, got, value)
			}
		}
	}
}

func TestCreateGuestStopsAtLimit(t *testing.T) {
	h := NewRouter(Dependencies{Guests: guests.NewMemoryRegistry(1)})

	if rec := send(t, h, http.MethodPost, "/api/v1/guests", "", ""); rec.Code != http.StatusCreated {
		t.Fatalf("first guest: status=%d", rec.Code)
	}
	rec := send(t, h, http.MethodPost, "/api/v1/guests", "", "")
	if rec.Code != http.StatusServiceUnavailable || decodeError(t, rec).Code != "guest_limit_reached" {
		t.Fatalf("over limit: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestPanicReturnsGenericError(t *testing.T) {
	h := withSecurity(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("database password is hunter2")
	}), nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError || decodeError(t, rec).Code != "internal_error" {
		t.Fatalf("status=%d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Fatal("internal details leaked to the client")
	}
}
