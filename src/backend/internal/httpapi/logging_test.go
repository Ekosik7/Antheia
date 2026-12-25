package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log"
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

const personalEmail = "anna.smith@example.com"

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	out, flags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(out)
		log.SetFlags(flags)
	})
	return &buf
}

func assertNoLeak(t *testing.T, where, text string, secrets ...string) {
	t.Helper()
	for _, s := range secrets {
		if strings.Contains(text, s) {
			t.Fatalf("%s contains %q: %s", where, s, text)
		}
	}
}

func panickingMux(value any) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/closet/items/{id}", func(http.ResponseWriter, *http.Request) {
		panic(value)
	})
	return withSecurity(mux, func(r *http.Request) string {
		_, pattern := mux.Handler(r)
		return pattern
	})
}

func TestPanicLogHidesRequestData(t *testing.T) {
	logs := captureLog(t)
	h := panickingMux("database password is hunter2 for " + personalEmail)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/closet/items/"+personalEmail+"?token=qwerty123", strings.NewReader(`{"note":"private-body"}`))
	req.Header.Set(guestHeader, guestA)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", rec.Code)
	}
	got := logs.String()
	if !strings.Contains(got, "panic on PUT /api/v1/closet/items/{id}: value of type string") {
		t.Fatalf("log lost the debugging context: %s", got)
	}
	assertNoLeak(t, "log", got, "hunter2", personalEmail, "qwerty123", "private-body", guestA)
	assertNoLeak(t, "response", rec.Body.String(), "hunter2", personalEmail)
}

func TestPanicLogHidesUnusualMethod(t *testing.T) {
	logs := captureLog(t)
	req := httptest.NewRequest("X-"+strings.ToUpper(strings.Split(personalEmail, "@")[0]), "/api/v1/closet/items/x", nil)
	panickingMux("boom").ServeHTTP(httptest.NewRecorder(), req)

	if !strings.Contains(logs.String(), "panic on OTHER ") {
		t.Fatalf("log = %s", logs.String())
	}
	assertNoLeak(t, "log", logs.String(), "ANNA")
}

func TestPanicLogKeepsRuntimeErrors(t *testing.T) {
	logs := captureLog(t)
	h := withSecurity(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		var m map[string]int
		m["x"]++
	}), nil)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/private/"+personalEmail, nil))

	got := logs.String()
	if !strings.Contains(got, "GET unknown route: assignment to entry in nil map") {
		t.Fatalf("log = %s", got)
	}
	assertNoLeak(t, "log", got, personalEmail)
}

type failingCloset struct {
	closet.Repository
}

func (failingCloset) List(context.Context, string) ([]closet.Item, error) {
	return nil, errors.New("storage unavailable: connection refused")
}

func TestInternalErrorHidesDetails(t *testing.T) {
	logs := captureLog(t)
	reg := guests.NewMemoryRegistry(guests.DefaultMaxGuests)
	reg.Add(guestA)
	h := NewRouter(Dependencies{
		Guests:      reg,
		Preferences: preferences.NewMemoryRepository(),
		Closet:      failingCloset{},
		Consent:     consent.NewMemoryRepository(),
		Photos:      photos.NewMemoryRepository(photos.DefaultMaxTotalBytes),
	})

	rec := send(t, h, http.MethodGet, itemsPath, guestA, "")
	if rec.Code != http.StatusInternalServerError || decodeError(t, rec).Code != "internal_error" {
		t.Fatalf("status=%d", rec.Code)
	}
	assertNoLeak(t, "response", rec.Body.String(), "storage unavailable", "connection refused")
	if !strings.Contains(logs.String(), "storage unavailable") {
		t.Fatalf("log must keep the internal cause for developers: %s", logs.String())
	}
	assertNoLeak(t, "log", logs.String(), guestA)
}

func TestNormalRequestsWriteNoLogs(t *testing.T) {
	logs := captureLog(t)
	h := newTestRouter()
	send(t, h, http.MethodPut, "/api/v1/style-dna", guestA, `{"styles":["casual"],"region":"Almaty"}`)
	send(t, h, http.MethodPost, itemsPath, guestA, `{"category":"top","colors":["red"]}`)
	send(t, h, http.MethodGet, itemsPath, "bad-id", "")
	send(t, h, http.MethodPost, itemsPath, guestA, `{"bad json`)

	if logs.Len() != 0 {
		t.Fatalf("ordinary and rejected requests must not be logged: %s", logs.String())
	}
}
