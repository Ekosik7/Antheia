package fields

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func NormalizeList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, strings.ToLower(strings.TrimSpace(v)))
	}
	return out
}

func ValidateList(errs map[string]string, field string, values []string, maxItems, maxLength int) {
	if len(values) > maxItems {
		errs[field] = fmt.Sprintf("must contain at most %d items", maxItems)
		return
	}
	seen := make(map[string]bool, len(values))
	for _, v := range values {
		switch {
		case v == "":
			errs[field] = "items must not be empty"
			return
		case utf8.RuneCountInString(v) > maxLength:
			errs[field] = fmt.Sprintf("items must be at most %d characters", maxLength)
			return
		case seen[v]:
			errs[field] = fmt.Sprintf("duplicate item %q", v)
			return
		}
		seen[v] = true
	}
}

func ValidateLength(errs map[string]string, field, value string, max int) {
	if utf8.RuneCountInString(value) > max {
		errs[field] = fmt.Sprintf("must be at most %d characters", max)
	}
}
