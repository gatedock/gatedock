package gateway

import (
	"net/http"
	"net/url"
	"strings"
	"unicode"
)

const returnCookieName = "gatedock_return"

// SafeReturnPath accepts only a same-origin relative path. It rejects open
// redirects such as absolute URLs, protocol-relative URLs, and backslash tricks.
func SafeReturnPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "/"
	}
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}
	for _, c := range raw {
		if c < 0x20 || c == 0x7f || c == '\\' || unicode.IsSpace(c) {
			return "/"
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || u.Scheme != "" || u.User != nil {
		return "/"
	}
	if u.Path == "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return "/"
	}
	out := u.EscapedPath()
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	if out == "" {
		return "/"
	}
	return out
}

func returnPathFromRequest(r *http.Request) string {
	if r == nil {
		return "/"
	}
	if q := strings.TrimSpace(r.URL.Query().Get("return")); q != "" {
		return SafeReturnPath(q)
	}
	if c, err := r.Cookie(returnCookieName); err == nil {
		return SafeReturnPath(c.Value)
	}
	return "/"
}

func setReturnCookie(w http.ResponseWriter, path string, secure bool) {
	path = SafeReturnPath(path)
	http.SetCookie(w, &http.Cookie{
		Name:     returnCookieName,
		Value:    path,
		Path:     "/",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearReturnCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     returnCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func loginURL(returnPath string) string {
	ret := SafeReturnPath(returnPath)
	if ret == "/" {
		return "/login"
	}
	return "/login?return=" + url.QueryEscape(ret)
}
