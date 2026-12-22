package closet

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func validItem() Item {
	return Item{Category: "top", Colors: []string{"navy"}, Size: "M", Style: "casual"}
}

func TestNormalizeItem(t *testing.T) {
	it := Item{Category: " TOP ", Colors: []string{" Navy "}, Size: " M ", Style: " Casual "}.Normalize()

	if it.Category != "top" || it.Colors[0] != "navy" || it.Size != "M" || it.Style != "casual" {
		t.Fatalf("item not normalized: %+v", it)
	}
}

func TestValidateAcceptsItemWithoutOptionalFields(t *testing.T) {
	it := Item{Category: "shoes", Colors: []string{"white"}}.Normalize()
	if errs := Validate(it); len(errs) != 0 {
		t.Fatalf("valid item rejected: %v", errs)
	}
}

func TestValidateRejectsInvalidItems(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(*Item)
		field string
	}{
		{"missing category", func(it *Item) { it.Category = "" }, "category"},
		{"unknown category", func(it *Item) { it.Category = "hat" }, "category"},
		{"no colors", func(it *Item) { it.Colors = nil }, "colors"},
		{"empty color", func(it *Item) { it.Colors = []string{" "} }, "colors"},
		{"duplicate color", func(it *Item) { it.Colors = []string{"red", "RED"} }, "colors"},
		{"too many colors", func(it *Item) { it.Colors = strings.Split("a,b,c,d,e,f,g,h,i,j,k", ",") }, "colors"},
		{"long size", func(it *Item) { it.Size = strings.Repeat("x", MaxSizeLength+1) }, "size"},
		{"long style", func(it *Item) { it.Style = strings.Repeat("s", MaxValueLength+1) }, "style"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			it := validItem()
			tc.edit(&it)
			errs := Validate(it.Normalize())
			if _, ok := errs[tc.field]; !ok {
				t.Fatalf("expected error on %q, got %v", tc.field, errs)
			}
		})
	}
}

func TestMemoryRepositoryCRUD(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()

	first, err := repo.Create(ctx, "guest-a", validItem())
	if err != nil || first.ID == "" {
		t.Fatalf("create: item=%+v err=%v", first, err)
	}
	second, _ := repo.Create(ctx, "guest-a", Item{Category: "shoes", Colors: []string{"white"}})
	if second.ID == first.ID {
		t.Fatal("ids must be unique")
	}

	list, _ := repo.List(ctx, "guest-a")
	if len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Fatalf("list must keep creation order, got %+v", list)
	}

	first.Colors = []string{"black"}
	if found, _ := repo.Update(ctx, "guest-a", first); !found {
		t.Fatal("update of existing item must succeed")
	}
	got, _, _ := repo.Get(ctx, "guest-a", first.ID)
	if got.Colors[0] != "black" {
		t.Fatalf("update not stored: %+v", got)
	}

	if found, _ := repo.Delete(ctx, "guest-a", first.ID); !found {
		t.Fatal("delete of existing item must succeed")
	}
	if _, found, _ := repo.Get(ctx, "guest-a", first.ID); found {
		t.Fatal("deleted item must be gone")
	}
	if found, _ := repo.Delete(ctx, "guest-a", first.ID); found {
		t.Fatal("second delete must report not found")
	}
}

func TestMemoryRepositoryStopsAtItemLimit(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	for i := 0; i < MaxItemsPerOwner; i++ {
		if _, err := repo.Create(ctx, "guest-a", validItem()); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}

	if _, err := repo.Create(ctx, "guest-a", validItem()); !errors.Is(err, ErrLimitReached) {
		t.Fatalf("err = %v, want ErrLimitReached", err)
	}
	if _, err := repo.Create(ctx, "guest-b", validItem()); err != nil {
		t.Fatalf("limit must be per owner, got %v", err)
	}
}

func TestMemoryRepositoryIsolatesOwners(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	item, _ := repo.Create(ctx, "guest-a", validItem())

	if list, _ := repo.List(ctx, "guest-b"); len(list) != 0 {
		t.Fatalf("guest-b sees guest-a items: %+v", list)
	}
	if _, found, _ := repo.Get(ctx, "guest-b", item.ID); found {
		t.Fatal("guest-b can read guest-a item")
	}
	item.Colors = []string{"red"}
	if found, _ := repo.Update(ctx, "guest-b", item); found {
		t.Fatal("guest-b can update guest-a item")
	}
	if found, _ := repo.Delete(ctx, "guest-b", item.ID); found {
		t.Fatal("guest-b can delete guest-a item")
	}
	if got, found, _ := repo.Get(ctx, "guest-a", item.ID); !found || got.Colors[0] != "navy" {
		t.Fatalf("guest-a item changed: %+v", got)
	}
}
