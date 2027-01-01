// Package slug validates GateDock machine identifiers: Docked App IDs,
// app-provided role IDs, capability types, and custom role names.
package slug

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// MaxLen is the maximum identifier length in bytes (ASCII).
const MaxLen = 63

// Pattern is the shared slug form. Colon is reserved as the namespace separator
// and is not allowed inside a slug.
const Pattern = `^[a-z][a-z0-9]*([.-][a-z0-9]+)*$`

var pattern = regexp.MustCompile(Pattern)

var reservedAppIDs = []string{"iam", "inventory", "audit", "apidocs", "system", "console", "auth", "mcp"}

// ReservedAppIDs are GateDock-owned instance ids. They cannot be used as a
// docked App ID, and the "<id>:" prefix is reserved for app-provided or
// built-in roles.
func ReservedAppIDs() []string {
	out := make([]string, len(reservedAppIDs))
	copy(out, reservedAppIDs)
	return out
}

// IsReservedAppID reports whether id is a reserved GateDock instance id.
func IsReservedAppID(id string) bool {
	for _, reserved := range reservedAppIDs {
		if id == reserved {
			return true
		}
	}
	return false
}

// Validate reports whether value is a machine slug.
func Validate(value string) error {
	if value == "" {
		return fmt.Errorf("must be a lowercase slug")
	}
	if len(value) > MaxLen {
		return fmt.Errorf("must be %d characters or fewer", MaxLen)
	}
	if strings.Contains(value, ":") {
		return fmt.Errorf("must not contain a colon")
	}
	for _, r := range value {
		if r > unicode.MaxASCII {
			return fmt.Errorf("must be a lowercase slug")
		}
		if unicode.IsUpper(r) {
			return fmt.Errorf("must be lowercase")
		}
	}
	if value[0] < 'a' || value[0] > 'z' {
		return fmt.Errorf("must start with a lowercase letter")
	}
	if strings.HasPrefix(value, ".") || strings.HasPrefix(value, "-") ||
		strings.HasSuffix(value, ".") || strings.HasSuffix(value, "-") {
		return fmt.Errorf("must not start or end with a dot or dash")
	}
	if strings.Contains(value, "..") || strings.Contains(value, "--") ||
		strings.Contains(value, ".-") || strings.Contains(value, "-.") {
		return fmt.Errorf("must not contain consecutive dots or dashes")
	}
	if !pattern.MatchString(value) {
		return fmt.Errorf("must be a lowercase slug")
	}
	return nil
}

// ValidateAppID checks a Docked App ID: slug form, and not reserved.
func ValidateAppID(id string) error {
	if err := Validate(id); err != nil {
		return fmt.Errorf("app id %q %s", id, err.Error())
	}
	if IsReservedAppID(id) {
		return fmt.Errorf("app id %q is reserved", id)
	}
	return nil
}

// Valid reports whether value matches the slug rule.
func Valid(value string) bool {
	return Validate(value) == nil
}
