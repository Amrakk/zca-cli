package domain

import (
	"strings"
	"unicode"
)

// normalizeName normalizes the name by converting to lowercase and removing non-alphanumeric characters
func normalizeName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}
