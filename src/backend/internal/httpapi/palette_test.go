package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/palette"
)

type fakeEstimator struct {
	calls  int
	got    palette.Image
	result palette.Estimate
	err    error
}

func (f *fakeEstimator) Estimate(_ context.Context, img palette.Image) (palette.Estimate, error) {
	f.calls++
	f.got = img
	return f.result, f.err
}

func autumnEstimate() palette.Estimate {
	season := "autumn"
	return palette.Estimate{
		ModelVersion:    "baseline-0",
		Quality:         palette.Quality{Usable: true, Flags: []string{}},
		SuggestedColors: []string{"#1f3a5f"},
		Season:          &season,
		Uncertainty:     0.7,
	}
}

func estimatePath(photoID string) string {
	return photosPath + "/" + photoID + "/palette-estimate"
}

func paletteRouter(t *testing.T, est palette.Estimator) (http.Handler, string, []byte) {
	t.Helper()
	deps := testDeps()
	deps.Palette = est
	h := NewRouter(deps)
	grantConsent(t, h, guestA)
	data := encodeTestImage(t, "jpeg")
	rec := upload(t, h, guestA, data)
	var p struct{ ID string }
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.ID == "" {
		t.Fatalf("upload: status=%d body=%s", rec.Code, rec.Body.String())
	}
	return h, p.ID, data
}

func TestPaletteEstimateReturnsResult(t *testing.T) {
	fake := &fakeEstimator{result: autumnEstimate()}
	h, id, data := paletteRouter(t, fake)

	rec := send(t, h, http.MethodPost, estimatePath(id), guestA, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out paletteEstimateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.PhotoID != id || out.Estimate.ModelVersion != "baseline-0" || out.Estimate.Season == nil || *out.Estimate.Season != "autumn" {
		t.Fatalf("response = %+v", out)
	}
	if fake.calls != 1 || fake.got.Format != "jpeg" || !bytes.Equal(fake.got.Data, data) {
		t.Fatalf("estimator got calls=%d format=%q", fake.calls, fake.got.Format)
	}
	if strings.Contains(rec.Body.String(), `"data"`) {
		t.Fatalf("response contains photo bytes: %s", rec.Body.String())
	}
}

func TestPaletteEstimateRequiresCurrentConsent(t *testing.T) {
	fake := &fakeEstimator{result: autumnEstimate()}
	h, id, _ := paletteRouter(t, fake)
	send(t, h, http.MethodPut, consentPath, guestA, `{"photoProcessing":false}`)

	rec := send(t, h, http.MethodPost, estimatePath(id), guestA, "")
	if rec.Code != http.StatusForbidden || decodeError(t, rec).Code != "consent_required" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if fake.calls != 0 {
		t.Fatal("photo was analysed after consent was withdrawn")
	}
}

func TestPaletteEstimateOnlyForOwnPhoto(t *testing.T) {
	fake := &fakeEstimator{result: autumnEstimate()}
	h, id, _ := paletteRouter(t, fake)
	grantConsent(t, h, guestB)

	other := send(t, h, http.MethodPost, estimatePath(id), guestB, "")
	missing := send(t, h, http.MethodPost, estimatePath(strings.Repeat("0", 32)), guestB, "")
	if other.Code != http.StatusNotFound || other.Body.String() != missing.Body.String() {
		t.Fatalf("other guest: status=%d body=%s", other.Code, other.Body.String())
	}
	if fake.calls != 0 {
		t.Fatal("another guest's photo was analysed")
	}
	if rec := send(t, h, http.MethodPost, estimatePath(id), "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no guest: status=%d", rec.Code)
	}
}

func TestPaletteEstimateWhenServiceIsOff(t *testing.T) {
	h, id, _ := paletteRouter(t, nil)

	rec := send(t, h, http.MethodPost, estimatePath(id), guestA, "")
	if rec.Code != http.StatusServiceUnavailable || decodeError(t, rec).Code != "palette_unavailable" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := send(t, h, http.MethodGet, photosPath+"/"+id, guestA, ""); rec.Code != http.StatusOK {
		t.Fatalf("rest of the API broke: status=%d", rec.Code)
	}
}

func TestPaletteEstimateMapsServiceErrors(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{palette.ErrUnavailable, http.StatusServiceUnavailable, "palette_unavailable"},
		{context.DeadlineExceeded, http.StatusServiceUnavailable, "palette_unavailable"},
		{palette.ErrServiceFailed, http.StatusBadGateway, "palette_failed"},
		{palette.ErrBadResponse, http.StatusBadGateway, "palette_failed"},
		{errors.New("unexpected"), http.StatusInternalServerError, "internal_error"},
	}
	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			captureLog(t)
			h, id, _ := paletteRouter(t, &fakeEstimator{err: tc.err})
			rec := send(t, h, http.MethodPost, estimatePath(id), guestA, "")
			if rec.Code != tc.status || decodeError(t, rec).Code != tc.code {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestPaletteEstimateLogsNoPersonalData(t *testing.T) {
	logs := captureLog(t)
	h, id, _ := paletteRouter(t, &fakeEstimator{err: palette.ErrBadResponse})
	send(t, h, http.MethodPost, estimatePath(id), guestA, "")

	assertNoLeak(t, "log", logs.String(), guestA, id)
	if !strings.Contains(logs.String(), "palette estimate failed") {
		t.Fatalf("log = %s", logs.String())
	}
}

func TestPaletteEstimateThroughRealClient(t *testing.T) {
	var gotType string
	var gotBody []byte
	python := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		io.WriteString(w, `{"modelVersion":"baseline-0","quality":{"usable":false,"flags":["no_face"]},"suggestedColors":[],"season":null,"uncertainty":1}`)
	}))
	defer python.Close()
	client, err := palette.NewClient(python.URL, 2*time.Second)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	h, id, data := paletteRouter(t, client)

	rec := send(t, h, http.MethodPost, estimatePath(id), guestA, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"flags":["no_face"]`) {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotType != "image/jpeg" || !bytes.Equal(gotBody, data) {
		t.Fatalf("service got type=%q len=%d", gotType, len(gotBody))
	}
	if strings.Contains(rec.Body.String(), guestA) {
		t.Fatal("guest ID leaked into the response")
	}
}
