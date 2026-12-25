package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/Ekosik7/Antheia/backend/internal/closet"
	"github.com/Ekosik7/Antheia/backend/internal/consent"
	"github.com/Ekosik7/Antheia/backend/internal/guests"
	"github.com/Ekosik7/Antheia/backend/internal/httpapi"
	"github.com/Ekosik7/Antheia/backend/internal/photos"
	"github.com/Ekosik7/Antheia/backend/internal/preferences"
)

const defaultListenAddr = ":8080"

func main() {
	addr := os.Getenv("BACKEND_LISTEN_ADDR")
	if addr == "" {
		addr = defaultListenAddr
	}

	srv := &http.Server{
		Addr: addr,
		Handler: httpapi.NewRouter(httpapi.Dependencies{
			StylistURL:  os.Getenv("AI_SERVICE_BASE_URL"),
			Guests:      guests.NewMemoryRegistry(guests.DefaultMaxGuests),
			Preferences: preferences.NewMemoryRepository(),
			Closet:      closet.NewMemoryRepository(),
			Consent:     consent.NewMemoryRepository(),
			Photos:      photos.NewMemoryRepository(photos.DefaultMaxTotalBytes),
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		log.Printf("antheia backend listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
