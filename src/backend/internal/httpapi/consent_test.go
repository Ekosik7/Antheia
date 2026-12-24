package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/consent"
)

const consentPath = "/api/v1/photo-consent"

func decodeConsent(t *testing.T, rec *httptest.ResponseRecorder) consent.Consent {
	t.Helper()
	var c consent.Consent
	if err := json.NewDecoder(rec.Body).Decode(&c); err != nil {
		t.Fatalf("decode consent: %v", err)
	}
	return c
}

func TestConsentDefaultsToNotConsented(t *testing.T) {
	rec := send(t, newTestRouter(), http.MethodGet, consentPath, guestA, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"photoProcessing":false,"updatedAt":null}` {
		t.Fatalf("body = %s", body)
	}
}

func TestConsentGrantThenWithdraw(t *testing.T) {
	h := newTestRouter()
	before := time.Now().UTC().Add(-time.Second)

	rec := send(t, h, http.MethodPut, consentPath, guestA, `{"photoProcessing":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("grant: status=%d body=%s", rec.Code, rec.Body.String())
	}
	granted := decodeConsent(t, rec)
	if !granted.PhotoProcessing || granted.UpdatedAt == nil || granted.UpdatedAt.Before(before) {
		t.Fatalf("granted = %+v", granted)
	}
	if got := decodeConsent(t, send(t, h, http.MethodGet, consentPath, guestA, "")); !got.PhotoProcessing {
		t.Fatal("GET after grant must return true")
	}

	if rec := send(t, h, http.MethodPut, consentPath, guestA, `{"photoProcessing":false}`); rec.Code != http.StatusOK {
		t.Fatalf("withdraw: status=%d", rec.Code)
	}
	got := decodeConsent(t, send(t, h, http.MethodGet, consentPath, guestA, ""))
	if got.PhotoProcessing || got.UpdatedAt == nil {
		t.Fatalf("after withdraw = %+v, want false with timestamp", got)
	}
}

func TestConsentRequiresExplicitValue(t *testing.T) {
	h := newTestRouter()

	cases := map[string]struct {
		body string
		code string
	}{
		"empty object":  {`{}`, "validation_failed"},
		"null":          {`{"photoProcessing":null}`, "validation_failed"},
		"string yes":    {`{"photoProcessing":"yes"}`, "invalid_json"},
		"number":        {`{"photoProcessing":1}`, "invalid_json"},
		"unknown field": {`{"photoProcessing":true,"scope":"all"}`, "unknown_field"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := send(t, h, http.MethodPut, consentPath, guestA, tc.body)
			if rec.Code != http.StatusBadRequest || decodeError(t, rec).Code != tc.code {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}

	if got := decodeConsent(t, send(t, h, http.MethodGet, consentPath, guestA, "")); got.PhotoProcessing || got.UpdatedAt != nil {
		t.Fatalf("rejected requests must not change consent, got %+v", got)
	}
}

func TestConsentIsPerGuestAndProtected(t *testing.T) {
	h := newTestRouter()
	send(t, h, http.MethodPut, consentPath, guestA, `{"photoProcessing":true}`)

	if got := decodeConsent(t, send(t, h, http.MethodGet, consentPath, guestB, "")); got.PhotoProcessing {
		t.Fatal("guest B must not see guest A consent")
	}
	if rec := send(t, h, http.MethodGet, consentPath, "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no guest: status=%d, want 401", rec.Code)
	}
	if rec := send(t, h, http.MethodPut, consentPath, "cccccccccccccccccccccccccccccccc", `{"photoProcessing":true}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown guest: status=%d, want 401", rec.Code)
	}
	rec := send(t, h, http.MethodPost, consentPath, guestA, `{"photoProcessing":true}`)
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, PUT" {
		t.Fatalf("POST: status=%d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}
