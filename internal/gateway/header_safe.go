package gateway

import (
	"strings"
	"unicode"
)

// headerSafe strips characters that cannot appear in an HTTP header value.
// Group and role names are never placed in identity headers; this still
// keeps usernames and display names from injecting CR/LF.
func headerSafe(value string) string {
	if value == "" {
		return value
	}
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		if r == '\r' || r == '\n' || r == 0 || unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
