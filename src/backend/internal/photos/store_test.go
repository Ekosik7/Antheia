package photos

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func TestLoadReturnsValidatedBytes(t *testing.T) {
	jpg := makeJPEG(t)
	data, info, err := Load(bytes.NewReader(jpg))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !bytes.Equal(data, jpg) || info.Format != "jpeg" {
		t.Fatalf("data len=%d info=%+v", len(data), info)
	}

	if data, _, err := Load(bytes.NewReader([]byte("not an image"))); !errors.Is(err, ErrUnsupportedType) || data != nil {
		t.Fatalf("invalid file: data=%v err=%v", data, err)
	}
}

func TestStoreCreateAndGet(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository(DefaultMaxTotalBytes)
	data := []byte{1, 2, 3, 4}

	created, err := repo.Create(ctx, "guest-a", Photo{Format: "jpeg", Data: data})
	if err != nil || created.ID == "" || created.Size != 4 {
		t.Fatalf("create: photo=%+v err=%v", created, err)
	}
	data[0] = 9

	got, found, _ := repo.Get(ctx, "guest-a", created.ID)
	if !found || got.Data[0] != 1 {
		t.Fatalf("stored photo changed from outside: found=%v data=%v", found, got.Data)
	}
	got.Data[1] = 9
	again, _, _ := repo.Get(ctx, "guest-a", created.ID)
	if again.Data[1] != 2 {
		t.Fatal("returned photo shares memory with the store")
	}
}

func TestStoreIsolatesOwners(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository(DefaultMaxTotalBytes)
	created, _ := repo.Create(ctx, "guest-a", Photo{Data: []byte{1}})

	if _, found, _ := repo.Get(ctx, "guest-b", created.ID); found {
		t.Fatal("guest-b can read guest-a photo")
	}
}

func TestStoreLimits(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository(DefaultMaxTotalBytes)
	for i := 0; i < MaxPhotosPerOwner; i++ {
		if _, err := repo.Create(ctx, "guest-a", Photo{Data: []byte{1}}); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	if _, err := repo.Create(ctx, "guest-a", Photo{Data: []byte{1}}); !errors.Is(err, ErrOwnerLimit) {
		t.Fatalf("err = %v, want ErrOwnerLimit", err)
	}

	small := NewMemoryRepository(10)
	if _, err := small.Create(ctx, "guest-a", Photo{Data: make([]byte, 8)}); err != nil {
		t.Fatalf("first photo: %v", err)
	}
	if _, err := small.Create(ctx, "guest-b", Photo{Data: make([]byte, 3)}); !errors.Is(err, ErrStorageFull) {
		t.Fatalf("err = %v, want ErrStorageFull", err)
	}
}

func TestStoreListHidesDataAndKeepsOrder(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository(DefaultMaxTotalBytes)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	second, _ := repo.Create(ctx, "guest-a", Photo{Data: []byte{2}, CreatedAt: base.Add(time.Minute)})
	first, _ := repo.Create(ctx, "guest-a", Photo{Data: []byte{1}, CreatedAt: base})
	repo.Create(ctx, "guest-b", Photo{Data: []byte{3}, CreatedAt: base})

	list, err := repo.List(ctx, "guest-a")
	if err != nil || len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	for _, p := range list {
		if p.Data != nil {
			t.Fatal("list must not return photo bytes")
		}
	}
	if empty, _ := repo.List(ctx, "guest-c"); empty == nil || len(empty) != 0 {
		t.Fatalf("empty list = %#v", empty)
	}
}

func TestStoreDelete(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository(10)
	created, _ := repo.Create(ctx, "guest-a", Photo{Data: []byte{7, 7, 7, 7, 7, 7, 7, 7}})
	stored := repo.photos["guest-a"][created.ID].Data

	if deleted, _ := repo.Delete(ctx, "guest-b", created.ID); deleted {
		t.Fatal("guest-b deleted guest-a photo")
	}
	if deleted, _ := repo.Delete(ctx, "guest-a", created.ID); !deleted {
		t.Fatal("owner could not delete photo")
	}
	if _, found, _ := repo.Get(ctx, "guest-a", created.ID); found {
		t.Fatal("photo still readable after delete")
	}
	if !bytes.Equal(stored, make([]byte, 8)) {
		t.Fatalf("photo bytes were not wiped: %v", stored)
	}
	if deleted, _ := repo.Delete(ctx, "guest-a", created.ID); deleted {
		t.Fatal("second delete reported success")
	}
	if _, err := repo.Create(ctx, "guest-b", Photo{Data: make([]byte, 10)}); err != nil {
		t.Fatalf("storage was not freed: %v", err)
	}
	for i := 0; i < MaxPhotosPerOwner; i++ {
		p, _ := repo.Create(ctx, "guest-c", Photo{})
		repo.Delete(ctx, "guest-c", p.ID)
	}
	if _, err := repo.Create(ctx, "guest-c", Photo{}); err != nil {
		t.Fatalf("owner limit was not freed: %v", err)
	}
}
