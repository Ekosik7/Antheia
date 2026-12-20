package preferences

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxListItems   = 20
	MaxValueLength = 40
	MaxSizeLength  = 16
	MaxRegionLen   = 64
)

type Sizes struct {
	Top    string `json:"top"`
	Bottom string `json:"bottom"`
	Dress  string `json:"dress"`
	Shoes  string `json:"shoes"`
}

type Profile struct {
	Styles          []string `json:"styles"`
	PreferredColors []string `json:"preferredColors"`
	DislikedColors  []string `json:"dislikedColors"`
	Sizes           Sizes    `json:"sizes"`
	Region          string   `json:"region"`
}

type FieldErrors map[string]string

func (p Profile) Normalize() Profile {
	return Profile{
		Styles:          normalizeList(p.Styles),
		PreferredColors: normalizeList(p.PreferredColors),
		DislikedColors:  normalizeList(p.DislikedColors),
		Sizes: Sizes{
			Top:    strings.TrimSpace(p.Sizes.Top),
			Bottom: strings.TrimSpace(p.Sizes.Bottom),
			Dress:  strings.TrimSpace(p.Sizes.Dress),
			Shoes:  strings.TrimSpace(p.Sizes.Shoes),
		},
		Region: strings.TrimSpace(p.Region),
	}
}

func normalizeList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, strings.ToLower(strings.TrimSpace(v)))
	}
	return out
}

func Validate(p Profile) FieldErrors {
	errs := FieldErrors{}
	validateList(errs, "styles", p.Styles)
	validateList(errs, "preferredColors", p.PreferredColors)
	validateList(errs, "dislikedColors", p.DislikedColors)

	if _, failed := errs["dislikedColors"]; !failed {
		preferred := make(map[string]bool, len(p.PreferredColors))
		for _, c := range p.PreferredColors {
			preferred[c] = true
		}
		for _, c := range p.DislikedColors {
			if preferred[c] {
				errs["dislikedColors"] = fmt.Sprintf("color %q cannot be both preferred and disliked", c)
				break
			}
		}
	}

	validateLength(errs, "sizes.top", p.Sizes.Top, MaxSizeLength)
	validateLength(errs, "sizes.bottom", p.Sizes.Bottom, MaxSizeLength)
	validateLength(errs, "sizes.dress", p.Sizes.Dress, MaxSizeLength)
	validateLength(errs, "sizes.shoes", p.Sizes.Shoes, MaxSizeLength)
	validateLength(errs, "region", p.Region, MaxRegionLen)
	return errs
}

func validateList(errs FieldErrors, field string, values []string) {
	if len(values) > MaxListItems {
		errs[field] = fmt.Sprintf("must contain at most %d items", MaxListItems)
		return
	}
	seen := make(map[string]bool, len(values))
	for _, v := range values {
		switch {
		case v == "":
			errs[field] = "items must not be empty"
			return
		case utf8.RuneCountInString(v) > MaxValueLength:
			errs[field] = fmt.Sprintf("items must be at most %d characters", MaxValueLength)
			return
		case seen[v]:
			errs[field] = fmt.Sprintf("duplicate item %q", v)
			return
		}
		seen[v] = true
	}
}

func validateLength(errs FieldErrors, field, value string, max int) {
	if utf8.RuneCountInString(value) > max {
		errs[field] = fmt.Sprintf("must be at most %d characters", max)
	}
}
