package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Ekosik7/Antheia/backend/internal/stylist"
)

const stylistStreamTimeout = 3 * time.Minute

func stylistHandler(baseURL string) http.HandlerFunc {
	client := stylist.NewClient(baseURL)
	return func(w http.ResponseWriter, r *http.Request) {
		var input stylist.Request
		if !decodeJSONLimit(w, r, &input, stylist.MaxRequestBytes) {
			return
		}
		if strings.TrimSpace(input.Message) == "" || utf8.RuneCountInString(input.Message) > 2000 {
			writeError(w, http.StatusBadRequest, "validation_failed", "message must contain between 1 and 2000 characters")
			return
		}

		if len(input.History) > 12 || len(input.History)%2 != 0 || utf8.RuneCountInString(input.Profile) > 1200 ||
			(input.Language != "" && input.Language != "en" && input.Language != "ru") ||
			(input.Kind != "" && (input.Image == "" || (input.Kind != "portrait" && input.Kind != "outfit"))) {
			writeError(w, http.StatusBadRequest, "validation_failed", "invalid stylist context")
			return
		}
		for index, m := range input.History {
			if m.Role != [2]string{"user", "assistant"}[index%2] || strings.TrimSpace(m.Content) == "" || utf8.RuneCountInString(m.Content) > 1600 {
				writeError(w, http.StatusBadRequest, "validation_failed", "invalid chat history")
				return
			}
		}
		if input.Image != "" && !stylist.ValidPhoto(input.Image) {
			writeError(w, http.StatusBadRequest, "invalid_photo", "photo must be JPEG, up to 1 MiB and 1200 pixels per side")
			return
		}

		unavailable := func() {
			writeError(w, http.StatusServiceUnavailable, "stylist_unavailable", "stylist service is unavailable")
		}
		controller := http.NewResponseController(w)
		if err := controller.SetWriteDeadline(time.Now().Add(stylistStreamTimeout + 5*time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			unavailable()
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), stylistStreamTimeout)
		defer cancel()

		body, err := client.Stream(ctx, input)
		if err != nil {
			unavailable()
			return
		}
		defer body.Close()

		w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if err := controller.Flush(); err != nil {
			return
		}
		_, _ = io.Copy(stylistStreamWriter{w, controller}, body)
	}
}

type stylistStreamWriter struct {
	writer     io.Writer
	controller *http.ResponseController
}

func (s stylistStreamWriter) Write(p []byte) (int, error) {
	n, err := s.writer.Write(p)
	if err == nil {
		err = s.controller.Flush()
	}
	return n, err
}
