package iam

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gatedock/gatedock/internal/slug"
	"golang.org/x/text/unicode/norm"
)

// MaxPrincipalNameLen is the maximum group or role name length in characters.
const MaxPrincipalNameLen = 512

// InvalidNameError is returned when a group or role name fails validation.
type InvalidNameError struct {
	Msg string
}

func (e InvalidNameError) Error() string {
	if e.Msg == "" {
		return "invalid name"
	}
	return e.Msg
}

// ReservedAppIDs are GateDock-owned instance ids whose "<id>:" prefix is
// reserved for app-provided or built-in roles.
func ReservedAppIDs() []string {
	return slug.ReservedAppIDs()
}

// NormalizeCustomRoleName trims and validates a custom role Name as a machine slug.
func NormalizeCustomRoleName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", InvalidNameError{Msg: "name is required"}
	}
	if err := slug.Validate(name); err != nil {
		return "", InvalidNameError{Msg: "role name " + err.Error()}
	}
	return name, nil
}

// NormalizePrincipalName trims, NFC-normalizes, and validates a group or role name.
// Printable characters, including backslash and quotes, are allowed. Control
// characters and Unicode bidi/format characters are rejected.
func NormalizePrincipalName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", InvalidNameError{Msg: "name is required"}
	}
	if !utf8.ValidString(name) {
		return "", InvalidNameError{Msg: "name is not valid UTF-8"}
	}
	name = norm.NFC.String(name)
	if n := utf8.RuneCountInString(name); n > MaxPrincipalNameLen {
		return "", InvalidNameError{Msg: fmt.Sprintf("name must be at most %d characters", MaxPrincipalNameLen)}
	}
	for _, r := range name {
		if !principalNameRuneAllowed(r) {
			return "", InvalidNameError{Msg: "name contains a control or invisible Unicode character"}
		}
	}
	return name, nil
}

func principalNameRuneAllowed(r rune) bool {
	if r == utf8.RuneError {
		return false
	}
	if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Cs, unicode.Co, unicode.Zl, unicode.Zp) {
		return false
	}
	if unicode.Is(unicode.Bidi_Control, r) {
		return false
	}
	return unicode.IsPrint(r)
}

// NamesEqualFold reports whether two names are the same after case folding.
func NamesEqualFold(a, b string) bool {
	return strings.EqualFold(a, b)
}

// CustomRoleUsesAppPrefix reports whether a custom role name uses an
// "<app-id>:" prefix reserved for app-provided roles.
func CustomRoleUsesAppPrefix(name string, appIDs []string) (string, bool) {
	prefix, _, ok := strings.Cut(name, ":")
	if !ok || prefix == "" {
		return "", false
	}
	for _, id := range ReservedAppIDs() {
		if strings.EqualFold(prefix, id) {
			return prefix, true
		}
	}
	for _, id := range appIDs {
		if strings.EqualFold(prefix, id) {
			return prefix, true
		}
	}
	return "", false
}
