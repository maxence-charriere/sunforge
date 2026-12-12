package vi

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

func TimeSince(t time.Time) string {
	d := time.Since(t)
	d = d.Round(d)

	var unit string
	var count float64

	switch {
	case d.Hours() > 24*30*12:
		count = d.Hours() / float64(24*30*12)
		unit = "year"

	case d.Hours() > 24*30:
		count = d.Hours() / float64(24*30)
		unit = "month"

	case d.Hours() >= 24:
		count = d.Hours() / float64(24)
		unit = "day"

	case d.Hours() >= 1:
		count = d.Hours()
		unit = "hour"

	case d.Minutes() >= 1:
		count = d.Minutes()
		unit = "minute"

	case d.Seconds() >= 1:
		count = d.Seconds()
		unit = "second"

	default:
		count = 1
		unit = "second"
	}

	if count >= 2 {
		unit += "s"
	}

	return fmt.Sprintf("%.f %s", count, unit)
}

func IfTrue[T any](b bool, v T) T {
	if b {
		return v
	}
	var zero T
	return zero
}

// Pluralize returns v unchanged when count is 1 or v is empty. Otherwise, it
// applies English pluralization rules while preserving capitalization, including
// a limited set of irregular and invariant nouns. For mixed-case input, letters
// retain the case at the corresponding position in v; additional letters use the
// case of its last character. It expects v to be a singular noun and does not
// handle all English exceptions.
func Pluralize(v string, count int) string {
	if count == 1 || v == "" {
		return v
	}

	original := []rune(v)
	plural := []rune(pluralize(strings.ToLower(v)))
	for i, r := range plural {
		source := original[min(i, len(original)-1)]
		if unicode.IsUpper(source) || unicode.IsTitle(source) {
			plural[i] = unicode.ToUpper(r)
		}
	}
	return string(plural)
}

func pluralize(v string) string {
	// Invariant
	switch v {
	case "sheep",
		"deer",
		"species",
		"aircraft":
		return v
	}

	// Irregular Plurals
	switch v {
	case "man":
		return "men"

	case "woman":
		return "women"

	case "child":
		return "children"

	case "foot":
		return "feet"

	case "tooth":
		return "teeth"

	case "mouse":
		return "mice"

	case "goose":
		return "geese"

	case "person":
		return "people"
	}

	// Words from Greek/Latin
	switch v {
	case "cactus":
		return "cacti"

	case "nucleus":
		return "nuclei"

	case "fungus":
		return "fungi"

	case "criterion":
		return "criteria"

	case "criteria":
		return "phenomena"

	case "colossus":
		return "colossi"
	}

	// Regular Plural Rules
	switch {
	case strings.HasSuffix(v, "s"),
		strings.HasSuffix(v, "sh"),
		strings.HasSuffix(v, "ch"),
		strings.HasSuffix(v, "x"),
		strings.HasSuffix(v, "z"):
		return v + "es"

	case strings.HasSuffix(v, "ay"),
		strings.HasSuffix(v, "ey"),
		strings.HasSuffix(v, "iy"),
		strings.HasSuffix(v, "oy"),
		strings.HasSuffix(v, "uy"):
		return v + "s"

	case strings.HasSuffix(v, "y"):
		return strings.TrimSuffix(v, "y") + "ies"

	case strings.HasSuffix(v, "f"):
		return strings.TrimSuffix(v, "f") + "ves"

	case strings.HasSuffix(v, "fe"):
		return strings.TrimSuffix(v, "fe") + "ves"

	default:
		return v + "s"
	}
}
