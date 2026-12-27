package httpapi

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/guests"
)

const stylistPath = "/api/v1/stylist/messages"

func stylistRouter(url string) http.Handler {
	registry := guests.NewMemoryRegistry(2)
	registry.Add(guestA)
	return NewRouter(Dependencies{Guests: registry, StylistURL: url})
}

func TestStylistRequiresGuest(t *testing.T) {
	rec := send(t, stylistRouter(""), http.MethodPost, stylistPath, "", `{"message":"test"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestStylistRejectsBadInput(t *testing.T) {
	for _, body := range []string{
		`{"message":"hi","history":[{"role":"system","content":"x"},{"role":"assistant","content":"y"}]}`,
		`{"message":"hi","kind":"portrait"}`, `{"message":"hi","language":"invalid"}`,
		`{"message":`, `{}`, `{"message":null}`, `{"message":42}`, `{"message":"  "}`,
		`{"message":"test","photo":"invalid"}`, `{"message":"` + strings.Repeat("я", 2001) + `"}`,
	} {
		rec := send(t, stylistRouter(""), http.MethodPost, stylistPath, guestA, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
	}
}

func TestStylistUnavailable(t *testing.T) {
	python := httptest.NewServer(http.NotFoundHandler())
	closedURL := python.URL
	python.Close()

	for _, url := range []string{"", closedURL} {
		rec := send(t, stylistRouter(url), http.MethodPost, stylistPath, guestA, `{"message":"test"}`)
		if rec.Code != http.StatusServiceUnavailable || decodeError(t, rec).Code != "stylist_unavailable" {
			t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body)
		}
	}
}

func TestStylistStreamsAndDoesNotLogConversation(t *testing.T) {
	const prompt = "private prompt test"
	const reply = "private model reply"
	var logs bytes.Buffer
	output := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(output) })

	finish := make(chan struct{})
	python := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/chat" || r.Header.Get("Origin") != "http://"+r.Host ||
			r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-Guest-ID") != "" {
			t.Error("request does not match the Python contract")
		}
		var got struct {
			Messages []struct{ Role, Content string }
			Profile  *string
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil || len(got.Messages) != 1 ||
			got.Messages[0].Role != "user" || got.Messages[0].Content != prompt || got.Profile == nil || *got.Profile != "" {
			t.Error("unexpected Python request body")
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		fmt.Fprintf(w, "{\"text\":%q}\n", reply)
		w.(http.Flusher).Flush()
		select {
		case <-finish:
			fmt.Fprintln(w, `{"done":true}`)
		case <-r.Context().Done():
		}
	}))
	defer python.Close()

	router := httptest.NewServer(stylistRouter(python.URL))
	defer router.Close()
	resp := postStylist(t, router.URL, `{"message":"`+prompt+`"}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/x-ndjson") {
		t.Fatalf("unexpected response status or content type: %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	reader := bufio.NewReader(resp.Body)
	if line, err := reader.ReadString('\n'); err != nil || line != fmt.Sprintf("{\"text\":%q}\n", reply) {
		t.Fatalf("first chunk did not arrive before upstream finished: %v", err)
	}
	close(finish)
	if tail, err := io.ReadAll(reader); err != nil || string(tail) != "{\"done\":true}\n" {
		t.Fatalf("unexpected stream completion: %v", err)
	}
	for _, secret := range []string{prompt, reply, guestA} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("conversation data appeared in logs")
		}
	}
}

func TestStylistCancelsUpstreamOnDisconnect(t *testing.T) {
	cancelled := make(chan struct{})
	python := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
			close(cancelled)
		case <-time.After(5 * time.Second):
		}
	}))
	defer python.Close()
	server := httptest.NewServer(stylistRouter(python.URL))
	defer server.Close()
	resp := postStylist(t, server.URL, `{"message":"test"}`)
	resp.Body.Close()
	select {
	case <-cancelled:
	case <-time.After(4 * time.Second):
		t.Fatal("upstream request was not cancelled")
	}
}

func postStylist(t *testing.T, baseURL, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, baseURL+stylistPath, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Guest-ID", guestA)
	client := http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestStylistForwardsPhotoForEnglishAnalysis(t *testing.T) {
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, image.NewRGBA(image.Rect(0, 0, 16, 16)), nil); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(jpegBytes.Bytes())
	python := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Language string
			Image    string
			Kind     string
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Language != "en" || input.Image != encoded || input.Kind != "outfit" {
			t.Error("unexpected model request")
		}
		io.WriteString(w, "{\"text\":\"A blue coat.\"}\n{\"done\":true}\n")
	}))
	defer python.Close()
	router := stylistRouter(python.URL)
	bad := send(t, router, http.MethodPost, stylistPath, guestA, `{"message":"describe","image":"not-jpeg"}`)
	if bad.Code != http.StatusBadRequest || decodeError(t, bad).Code != "invalid_photo" {
		t.Fatalf("unexpected invalid photo response: %d", bad.Code)
	}
	ok := send(t, router, http.MethodPost, stylistPath, guestA, `{"message":"describe","image":"`+encoded+`"}`)
	if ok.Code != http.StatusOK || !strings.Contains(ok.Body.String(), "A blue coat.") {
		t.Fatalf("unexpected photo response: %d", ok.Code)
	}
}

func TestStylistForwardsContextAndGuide(t *testing.T) {
	const stream = "{\"text\":\"ok\",\"guide\":{\"items\":[]}}\n{\"done\":true}\n"
	python := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got struct {
			Messages          []struct{ Role, Content string }
			Profile, Language string
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil || len(got.Messages) != 3 ||
			got.Messages[0].Content != "Образ" || got.Messages[1].Role != "assistant" ||
			got.Messages[2].Content != "Замени рубашку" || got.Profile != "Лето" || got.Language != "ru" {
			t.Error("missing conversation context")
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		io.WriteString(w, stream)
	}))
	defer python.Close()
	rec := send(t, stylistRouter(python.URL), http.MethodPost, stylistPath, guestA,
		`{"message":"Замени рубашку","profile":"Лето","language":"ru","history":[{"role":"user","content":"Образ"},{"role":"assistant","content":"Рубашка"}]}`)
	if rec.Code != http.StatusOK || rec.Body.String() != stream {
		t.Fatalf("unexpected stream: %d %s", rec.Code, rec.Body)
	}
}
