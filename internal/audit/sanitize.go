package audit

import (
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

// MaxNoteLen is the stored audit note limit.
const MaxNoteLen = 512

var (
	patTokenRE = regexp.MustCompile(`gd_[A-Za-z0-9_\-]+`)
	jwtRE      = regexp.MustCompile(`eyJ[A-Za-z0-9_\-]+=*\.[A-Za-z0-9_\-]+=*\.[A-Za-z0-9_\-+=]*`)
	bearerRE   = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._\-+/=]+`)
	secretKVRE = regexp.MustCompile(`(?i)((?:password|passwd|secret|token|authorization|discovery[_-]?key|client_secret|id_token|access_token|refresh_token|assertion|samlresponse|code)=)([^&\s"]+)`)
)

// Sanitize redacts credential-shaped values from audit text.
// Usernames, token ids, and deny reasons are left intact.
func Sanitize(s string) string {
	if s == "" {
		return s
	}
	out := patTokenRE.ReplaceAllString(s, "gd_[redacted]")
	out = jwtRE.ReplaceAllString(out, "[redacted-jwt]")
	out = bearerRE.ReplaceAllString(out, "${1}[redacted]")
	out = secretKVRE.ReplaceAllString(out, "${1}[redacted]")
	return out
}

// LimitNote sanitizes and length-limits an audit note.
func LimitNote(s string) string {
	s = Sanitize(s)
	if utf8.RuneCountInString(s) <= MaxNoteLen {
		return s
	}
	runes := []rune(s)
	return string(runes[:MaxNoteLen])
}

// StatusReason returns the upstream reason phrase, or http.StatusText when the
// status line has no phrase (HTTP/2).
func StatusReason(statusLine string, code int) string {
	statusLine = strings.TrimSpace(statusLine)
	if i := strings.IndexByte(statusLine, ' '); i >= 0 {
		if phrase := strings.TrimSpace(statusLine[i+1:]); phrase != "" {
			return phrase
		}
	}
	return http.StatusText(code)
}

// FillFailureNote uses the app note when present. For status >= 400 with no
// app note, it fills the sanitized reason phrase. Statuses under 400 stay empty.
func FillFailureNote(note string, status int, statusLine string) string {
	if strings.TrimSpace(note) != "" || status < 400 {
		return note
	}
	return LimitNote(StatusReason(statusLine, status))
}

// AuthNote builds a human-readable audit_note for auth lifecycle events.
func AuthNote(action, username string, detail any) string {
	method := detailString(detail, "method")
	reason := detailString(detail, "deny_reason")
	who := ""
	if username != "" {
		who = ` "` + username + `"`
	}
	switch action {
	case "login":
		switch method {
		case "oidc":
			return "signed in" + who + " with OIDC"
		case "saml":
			return "signed in" + who + " with SAML"
		case "local":
			return "signed in" + who + " with local password"
		default:
			if method != "" {
				return "signed in" + who + " with " + method
			}
			return "signed in" + who
		}
	case "login.failed":
		base := "login failed"
		if method != "" {
			base = method + " login failed"
		}
		if username != "" {
			base += " for" + who
		}
		if reason != "" {
			base += " (" + reason + ")"
		}
		return base
	case "logout":
		if username != "" {
			return "signed out" + who
		}
		return "signed out"
	case "auth.denied":
		base := "authentication denied"
		if reason != "" {
			base += " (" + reason + ")"
		}
		path := detailString(detail, "path")
		if path != "" {
			base += " for " + path
		}
		return base
	default:
		if action == "" {
			return "auth event"
		}
		return strings.ReplaceAll(action, ".", " ")
	}
}

func detailString(detail any, key string) string {
	switch d := detail.(type) {
	case map[string]string:
		return d[key]
	case map[string]any:
		if v, ok := d[key].(string); ok {
			return v
		}
	}
	return ""
}
