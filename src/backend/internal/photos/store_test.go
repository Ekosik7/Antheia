package photos

import (
	"bytes"
	"context"
	"errors"
	"testing"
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
