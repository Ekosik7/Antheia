package palette

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const validEstimate = `{"modelVersion":"baseline-0","quality":{"usable":true,"flags":["color_cast"]},"suggestedColors":["#1f3a5f","#c9a227"],"season":"autumn","uncertainty":0.7}`

var testImage = Image{Format: "jpeg", Data: []byte{0xff, 0xd8, 0xff, 1, 2, 3}}

func fakeService(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newTestClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	c, err := NewClient(baseURL, 2*time.Second)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	return c
}

func TestEstimateSendsImageAndParsesResult(t *testing.T) {
	var gotMethod, gotPath, gotType string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotType = r.Method, r.URL.Path, r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		io.WriteString(w, validEstimate)
	}))
	defer srv.Close()

	e, err := newTestClient(t, srv.URL+"/").Estimate(context.Background(), testImage)
	if err != nil {
		t.Fatalf("estimate: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != EstimatePath || gotType != "image/jpeg" || !bytes.Equal(gotBody, testImage.Data) {
		t.Fatalf("request: %s %s %s body=%v", gotMethod, gotPath, gotType, gotBody)
	}
	if e.ModelVersion != "baseline-0" || !e.Quality.Usable || len(e.SuggestedColors) != 2 || e.Season == nil || *e.Season != "autumn" || e.Uncertainty != 0.7 {
		t.Fatalf("estimate = %+v", e)
	}
}

func TestEstimateAcceptsUnusablePhoto(t *testing.T) {
	srv := fakeService(t, http.StatusOK, `{"modelVersion":"baseline-0","quality":{"usable":false,"flags":["too_dark","no_face"]},"suggestedColors":[],"season":null,"uncertainty":1}`)

	e, err := newTestClient(t, srv.URL).Estimate(context.Background(), Image{Format: "png", Data: []byte{1}})
	if err != nil || e.Quality.Usable || len(e.Quality.Flags) != 2 || e.Season != nil || e.SuggestedColors == nil {
		t.Fatalf("estimate = %+v err=%v", e, err)
	}
}

func TestEstimateRejectsBrokenContract(t *testing.T) {
	cases := map[string]string{
		"not json":              `hello`,
		"unknown field":         `{"modelVersion":"m","quality":{"usable":true,"flags":[]},"suggestedColors":[],"season":null,"uncertainty":0.5,"ethnicity":"x"}`,
		"two values":            validEstimate + validEstimate,
		"no model version":      `{"quality":{"usable":true,"flags":[]},"suggestedColors":[],"season":null,"uncertainty":0.5}`,
		"uncertainty above 1":   strings.Replace(validEstimate, `0.7`, `1.5`, 1),
		"negative uncertainty":  strings.Replace(validEstimate, `0.7`, `-0.1`, 1),
		"unknown season":        strings.Replace(validEstimate, `autumn`, `monsoon`, 1),
		"unknown flag":          strings.Replace(validEstimate, `color_cast`, `pretty`, 1),
		"duplicate flag":        strings.Replace(validEstimate, `["color_cast"]`, `["blurry","blurry"]`, 1),
		"bad color":             strings.Replace(validEstimate, `#1f3a5f`, `navy`, 1),
		"uppercase color":       strings.Replace(validEstimate, `#1f3a5f`, `#1F3A5F`, 1),
		"duplicate color":       strings.Replace(validEstimate, `#c9a227`, `#1f3a5f`, 1),
		"too many colors":       strings.Replace(validEstimate, `["#1f3a5f","#c9a227"]`, `["#000001","#000002","#000003","#000004","#000005","#000006","#000007","#000008","#000009","#00000a","#00000b","#00000c","#00000d"]`, 1),
		"unusable with colors":  strings.Replace(validEstimate, `"usable":true`, `"usable":false`, 1),
		"unusable without flag": `{"modelVersion":"m","quality":{"usable":false,"flags":[]},"suggestedColors":[],"season":null,"uncertainty":1}`,
		"too large":             `{"modelVersion":"` + strings.Repeat("m", MaxResponseBytes) + `"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			srv := fakeService(t, http.StatusOK, body)
			if _, err := newTestClient(t, srv.URL).Estimate(context.Background(), testImage); !errors.Is(err, ErrBadResponse) {
				t.Fatalf("err = %v, want ErrBadResponse", err)
			}
		})
	}
}

func TestEstimateServiceErrorHidesBody(t *testing.T) {
	srv := fakeService(t, http.StatusInternalServerError, `traceback: secret path /home/model`)

	_, err := newTestClient(t, srv.URL).Estimate(context.Background(), testImage)
	if !errors.Is(err, ErrServiceFailed) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("err = %v", err)
	}
}

func TestEstimateUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	addr := srv.URL
	srv.Close()

	_, err := newTestClient(t, addr).Estimate(context.Background(), testImage)
	if !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("err = %v", err)
	}
}

func TestEstimateTimesOut(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	c, _ := NewClient(srv.URL, 100*time.Millisecond)
	start := time.Now()
	_, err := c.Estimate(context.Background(), testImage)
	if !errors.Is(err, ErrUnavailable) || time.Since(start) > time.Second {
		t.Fatalf("err = %v after %v", err, time.Since(start))
	}
}

func TestEstimateStopsWhenCallerCancels(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := newTestClient(t, srv.URL).Estimate(ctx, testImage); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestEstimateDoesNotFollowRedirects(t *testing.T) {
	var leaked atomic.Bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked.Store(true)
	}))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+EstimatePath, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()

	_, err := newTestClient(t, srv.URL).Estimate(context.Background(), testImage)
	if !errors.Is(err, ErrServiceFailed) || leaked.Load() {
		t.Fatalf("err = %v, photo sent to redirect target: %v", err, leaked.Load())
	}
}

func TestEstimateRejectsBadImageBeforeSending(t *testing.T) {
	var called atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL)

	for _, img := range []Image{{Format: "gif", Data: []byte{1}}, {Format: "jpeg"}} {
		if _, err := c.Estimate(context.Background(), img); err == nil {
			t.Fatalf("image %+v accepted", img)
		}
	}
	if called.Load() {
		t.Fatal("invalid image was sent to the service")
	}
}

func TestNewClientValidatesAddress(t *testing.T) {
	if _, err := NewClient("  ", 0); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("empty: err = %v", err)
	}
	for _, addr := range []string{"ftp://host", "http://", "127.0.0.1:8090", "http://user:pass@host", "http://host?x=1", "http://host#f"} {
		if _, err := NewClient(addr, 0); err == nil {
			t.Fatalf("%q accepted", addr)
		}
	}
	c, err := NewClient("http://127.0.0.1:8090/base/", 0)
	if err != nil || c.endpoint != "http://127.0.0.1:8090/base"+EstimatePath || c.http.Timeout != DefaultTimeout {
		t.Fatalf("client = %+v err=%v", c, err)
	}
}
