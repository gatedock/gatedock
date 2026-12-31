// Package navlabel applies and sanitizes Docked App nav link label overrides.
package navlabel

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
)

// MaxLen is the maximum stored template length in Unicode code points.
const MaxLen = 500

const labelToken = "{label}"

var allowedTags = []string{"sup", "sub", "span", "small", "b", "strong", "i", "em", "mark"}

var (
	policyOnce sync.Once
	policy     *bluemonday.Policy
	strict     = bluemonday.StrictPolicy()
)

var (
	cssColor = regexp.MustCompile(`(?i)^(?:#[0-9a-f]{3,8}|[a-z]{1,32}|rgba?\(\s*[0-9.]+%?(?:\s*,\s*|\s+)[0-9.]+%?(?:\s*,\s*|\s+)[0-9.]+%?(?:\s*[,/]\s*[0-9.]+%?)?\s*\)|hsla?\(\s*[0-9.]+(?:deg)?(?:\s*,\s*|\s+)[0-9.]+%(?:\s*,\s*|\s+)[0-9.]+%(?:\s*[,/]\s*[0-9.]+%?)?\s*\))$`)
	cssLength = regexp.MustCompile(`(?i)^(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)$`)
	cssLengths = regexp.MustCompile(`(?i)^(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)(?:\s+(?:0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)){0,3}$`)
	cssFontSize = regexp.MustCompile(`(?i)^(?:xx-small|x-small|small|medium|large|x-large|xx-large|smaller|larger|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch|vh|vw)?)$`)
	cssFontWeight = regexp.MustCompile(`(?i)^(?:normal|bold|bolder|lighter|[1-9]00)$`)
	cssFontStyle = regexp.MustCompile(`(?i)^(?:normal|italic|oblique)$`)
	cssTextDecoration = regexp.MustCompile(`(?i)^(?:none|underline|overline|line-through)(?:\s+(?:underline|overline|line-through))*$`)
	cssLetterSpacing = regexp.MustCompile(`(?i)^(?:normal|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch)?)$`)
	cssVerticalAlign = regexp.MustCompile(`(?i)^(?:baseline|sub|super|top|text-top|middle|bottom|text-bottom|0|-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|em|rem|%|ex|ch)?)$`)
	cssOpacity = regexp.MustCompile(`(?i)^(?:0|1|0?\.[0-9]+|100%|[0-9]{1,2}%)$`)
)

func sanitizer() *bluemonday.Policy {
	policyOnce.Do(func() {
		p := bluemonday.NewPolicy()
		p.AllowElements(allowedTags...)
		p.AllowAttrs("style").OnElements(allowedTags...)
		allow := func(prop string, match *regexp.Regexp) {
			p.AllowStyles(prop).MatchingHandler(func(value string) bool {
				return cssValueOK(value) && match.MatchString(strings.TrimSpace(value))
			}).Globally()
		}
		allow("color", cssColor)
		allow("background-color", cssColor)
		allow("font-size", cssFontSize)
		allow("font-weight", cssFontWeight)
		allow("font-style", cssFontStyle)
		allow("text-decoration", cssTextDecoration)
		allow("padding", cssLengths)
		allow("padding-left", cssLength)
		allow("padding-right", cssLength)
		allow("margin-left", cssLength)
		allow("margin-right", cssLength)
		allow("border-radius", cssLengths)
		allow("letter-spacing", cssLetterSpacing)
		allow("vertical-align", cssVerticalAlign)
		allow("opacity", cssOpacity)
		policy = p
	})
	return policy
}

func cssValueOK(value string) bool {
	if strings.ContainsAny(value, `<>\`) {
		return false
	}
	lower := strings.ToLower(value)
	for _, bad := range []string{"url(", "expression", "javascript:", "@import"} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return true
}

// SanitizeHTML strips tags, attributes, and CSS that are not on the allowlist.
func SanitizeHTML(raw string) string {
	return sanitizer().Sanitize(raw)
}

// PlainText returns the text-only rendering of a label, with tags stripped.
func PlainText(raw string) string {
	return strings.TrimSpace(html.UnescapeString(strict.Sanitize(raw)))
}

// Normalize sanitizes an admin-supplied template and enforces the length cap.
// Empty or whitespace-only input stores as empty, which means no override.
func Normalize(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if utf8.RuneCountInString(trimmed) > MaxLen {
		return "", fmt.Errorf("nav_label_override must be at most %d characters", MaxLen)
	}
	cleaned := strings.TrimSpace(SanitizeHTML(trimmed))
	if utf8.RuneCountInString(cleaned) > MaxLen {
		return "", fmt.Errorf("nav_label_override must be at most %d characters", MaxLen)
	}
	return cleaned, nil
}

// Apply renders a stored template against a metadata nav label.
// Empty template leaves the metadata label unchanged. Every {label} is replaced
// with the metadata label. A template with no {label} replaces the label entirely.
func Apply(template, metadataLabel string) (htmlLabel, textLabel string) {
	if strings.TrimSpace(template) == "" {
		return metadataLabel, metadataLabel
	}
	cleaned := SanitizeHTML(template)
	escaped := html.EscapeString(metadataLabel)
	rendered := strings.ReplaceAll(cleaned, labelToken, escaped)
	htmlLabel = SanitizeHTML(rendered)
	textLabel = PlainText(htmlLabel)
	if textLabel == "" {
		textLabel = metadataLabel
	}
	return htmlLabel, textLabel
}
