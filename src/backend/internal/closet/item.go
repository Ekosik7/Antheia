package closet

import (
	"strings"

	"github.com/Ekosik7/Antheia/backend/internal/fields"
)

const (
	MaxColors      = 10
	MaxValueLength = 40
	MaxSizeLength  = 16
)

var Categories = []string{"top", "bottom", "dress", "shoes"}

type Item struct {
	ID       string   `json:"id"`
	Category string   `json:"category"`
	Colors   []string `json:"colors"`
	Size     string   `json:"size"`
	Style    string   `json:"style"`
}

func (it Item) Normalize() Item {
	return Item{
		ID:       it.ID,
		Category: strings.ToLower(strings.TrimSpace(it.Category)),
		Colors:   fields.NormalizeList(it.Colors),
		Size:     strings.TrimSpace(it.Size),
		Style:    strings.ToLower(strings.TrimSpace(it.Style)),
	}
}

func Validate(it Item) map[string]string {
	errs := map[string]string{}

	switch {
	case it.Category == "":
		errs["category"] = "is required"
	case !isCategory(it.Category):
		errs["category"] = "must be one of: " + strings.Join(Categories, ", ")
	}

	if len(it.Colors) == 0 {
		errs["colors"] = "at least one color is required"
	} else {
		fields.ValidateList(errs, "colors", it.Colors, MaxColors, MaxValueLength)
	}

	fields.ValidateLength(errs, "size", it.Size, MaxSizeLength)
	fields.ValidateLength(errs, "style", it.Style, MaxValueLength)
	return errs
}

func isCategory(c string) bool {
	for _, known := range Categories {
		if c == known {
			return true
		}
	}
	return false
}
