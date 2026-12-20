package preferences

import (
	"context"
	"strings"
	"testing"
)

func TestNormalizeTrimsAndLowercases(t *testing.T) {
	p := Profile{
		Styles:          []string{"  Casual "},
		PreferredColors: []string{"NAVY"},
		Sizes:           Sizes{Top: " M "},
		Region:          " KZ ",
	}.Normalize()

	if p.Styles[0] != "casual" || p.PreferredColors[0] != "navy" {
		t.Fatalf("lists not normalized: %+v", p)
	}
	if p.Sizes.Top != "M" || p.Region != "KZ" {
		t.Fatalf("sizes/region not trimmed: %+v", p)
	}
	if p.DislikedColors == nil {
		t.Fatal("nil list must become an empty list")
	}
}

func TestValidateAcceptsEmptyProfile(t *testing.T) {
	if errs := Validate(Profile{}.Normalize()); len(errs) != 0 {
		t.Fatalf("empty profile must be valid, got %v", errs)
	}
}

func TestValidateAcceptsFullProfile(t *testing.T) {
	p := Profile{
		Styles:          []string{"casual", "minimal"},
		PreferredColors: []string{"navy", "white"},
		DislikedColors:  []string{"orange"},
		Sizes:           Sizes{Top: "M", Bottom: "30", Shoes: "42"},
		Region:          "KZ",
	}.Normalize()
	if errs := Validate(p); len(errs) != 0 {
		t.Fatalf("valid profile rejected: %v", errs)
	}
}

func TestValidateRejectsInvalidFields(t *testing.T) {
	tooMany := make([]string, MaxListItems+1)
	for i := range tooMany {
		tooMany[i] = "style" + strings.Repeat("x", i)
	}

	cases := []struct {
		name  string
		p     Profile
		field string
	}{
		{"too many styles", Profile{Styles: tooMany}, "styles"},
		{"empty item", Profile{Styles: []string{"  "}}, "styles"},
		{"too long item", Profile{PreferredColors: []string{strings.Repeat("a", MaxValueLength+1)}}, "preferredColors"},
		{"duplicate after normalize", Profile{DislikedColors: []string{"Red", "red "}}, "dislikedColors"},
		{"preferred and disliked", Profile{PreferredColors: []string{"black"}, DislikedColors: []string{"Black"}}, "dislikedColors"},
		{"long size", Profile{Sizes: Sizes{Shoes: strings.Repeat("9", MaxSizeLength+1)}}, "sizes.shoes"},
		{"long region", Profile{Region: strings.Repeat("r", MaxRegionLen+1)}, "region"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := Validate(tc.p.Normalize())
			if _, ok := errs[tc.field]; !ok {
				t.Fatalf("expected error on %q, got %v", tc.field, errs)
			}
		})
	}
}

func TestMemoryRepositorySaveAndGet(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()

	if _, found, _ := repo.Get(ctx, "guest-a"); found {
		t.Fatal("new owner must have no profile")
	}

	saved := Profile{Styles: []string{"casual"}}.Normalize()
	if err := repo.Save(ctx, "guest-a", saved); err != nil {
		t.Fatalf("save: %v", err)
	}
	saved.Styles[0] = "changed outside"

	got, found, err := repo.Get(ctx, "guest-a")
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if got.Styles[0] != "casual" {
		t.Fatalf("stored profile was modified from outside: %+v", got)
	}

	if _, found, _ := repo.Get(ctx, "guest-b"); found {
		t.Fatal("another owner must not see guest-a profile")
	}
}
