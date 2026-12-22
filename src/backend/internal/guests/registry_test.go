package guests

import (
	"context"
	"errors"
	"regexp"
	"testing"
)

func TestCreateIssuesUniqueRandomIDs(t *testing.T) {
	ctx := context.Background()
	reg := NewMemoryRegistry(DefaultMaxGuests)
	format := regexp.MustCompile(`^[0-9a-f]{32}$`)

	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		id, err := reg.Create(ctx)
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if !format.MatchString(id) {
			t.Fatalf("id %q has unexpected format", id)
		}
		if seen[id] {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = true
		if ok, _ := reg.Exists(ctx, id); !ok {
			t.Fatalf("issued id %q is not registered", id)
		}
	}
}

func TestExistsRejectsUnknownID(t *testing.T) {
	reg := NewMemoryRegistry(DefaultMaxGuests)
	if ok, _ := reg.Exists(context.Background(), "00000000000000000000000000000000"); ok {
		t.Fatal("unknown id must not exist")
	}
}

func TestCreateStopsAtLimit(t *testing.T) {
	ctx := context.Background()
	reg := NewMemoryRegistry(2)
	reg.Create(ctx)
	reg.Create(ctx)

	if _, err := reg.Create(ctx); !errors.Is(err, ErrLimitReached) {
		t.Fatalf("err = %v, want ErrLimitReached", err)
	}
}
