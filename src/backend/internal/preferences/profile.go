package preferences

import (
	"fmt"
	"strings"

	"github.com/Ekosik7/Antheia/backend/internal/fields"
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
		Styles:          fields.NormalizeList(p.Styles),
		PreferredColors: fields.NormalizeList(p.PreferredColors),
		DislikedColors:  fields.NormalizeList(p.DislikedColors),
		Sizes: Sizes{
			Top:    strings.TrimSpace(p.Sizes.Top),
			Bottom: strings.TrimSpace(p.Sizes.Bottom),
			Dress:  strings.TrimSpace(p.Sizes.Dress),
			Shoes:  strings.TrimSpace(p.Sizes.Shoes),
		},
		Region: strings.TrimSpace(p.Region),
	}
}

func Validate(p Profile) FieldErrors {
	errs := FieldErrors{}
	fields.ValidateList(errs, "styles", p.Styles, MaxListItems, MaxValueLength)
	fields.ValidateList(errs, "preferredColors", p.PreferredColors, MaxListItems, MaxValueLength)
	fields.ValidateList(errs, "dislikedColors", p.DislikedColors, MaxListItems, MaxValueLength)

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

	fields.ValidateLength(errs, "sizes.top", p.Sizes.Top, MaxSizeLength)
	fields.ValidateLength(errs, "sizes.bottom", p.Sizes.Bottom, MaxSizeLength)
	fields.ValidateLength(errs, "sizes.dress", p.Sizes.Dress, MaxSizeLength)
	fields.ValidateLength(errs, "sizes.shoes", p.Sizes.Shoes, MaxSizeLength)
	fields.ValidateLength(errs, "region", p.Region, MaxRegionLen)
	return errs
}
