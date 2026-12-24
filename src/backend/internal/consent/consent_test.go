package consent

import (
	"context"
	"testing"
	"time"
)

func TestDefaultIsNotConsented(t *testing.T) {
	c, err := NewMemoryRepository().Get(context.Background(), "guest-a")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if c.PhotoProcessing || c.UpdatedAt != nil {
		t.Fatalf("default consent = %+v, want not consented", c)
	}
}

func TestSaveGrantAndWithdraw(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)

	if err := repo.Save(ctx, "guest-a", Consent{PhotoProcessing: true, UpdatedAt: &now}); err != nil {
		t.Fatalf("save: %v", err)
	}
	now = now.Add(time.Hour)

	got, _ := repo.Get(ctx, "guest-a")
	if !got.PhotoProcessing || got.UpdatedAt == nil || got.UpdatedAt.Hour() != 10 {
		t.Fatalf("stored consent = %+v", got)
	}

	if err := repo.Save(ctx, "guest-a", Consent{PhotoProcessing: false, UpdatedAt: &now}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if got, _ := repo.Get(ctx, "guest-a"); got.PhotoProcessing {
		t.Fatal("withdrawn consent must be false")
	}
}

func TestConsentIsPerOwner(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	now := time.Now()
	repo.Save(ctx, "guest-a", Consent{PhotoProcessing: true, UpdatedAt: &now})

	if got, _ := repo.Get(ctx, "guest-b"); got.PhotoProcessing {
		t.Fatal("guest-b must not inherit guest-a consent")
	}
}
