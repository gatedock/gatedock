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

const (
	loginReasonExpired        = "expired"
	loginReasonExpiredMessage = "Your session expired. Sign in to continue where you left off."
)

// loginReasonMessage maps a login reason code to fixed page text. Unknown
// codes produce no message so query text is never rendered.
func loginReasonMessage(code string) string {
	switch strings.TrimSpace(code) {
	case loginReasonExpired:
		return loginReasonExpiredMessage
	default:
		return ""
	}
}

func loginURL(returnPath string) string {
	return loginURLReason(returnPath, "")
}

func loginURLReason(returnPath, reason string) string {
	ret := SafeReturnPath(returnPath)
	q := url.Values{}
	if ret != "/" {
		q.Set("return", ret)
	}
	if loginReasonMessage(reason) != "" {
		q.Set("reason", loginReasonExpired)
	}
	if encoded := q.Encode(); encoded != "" {
		// Keep return first so existing login URLs stay stable when a reason is appended.
		if ret != "/" && q.Get("reason") != "" {
			return "/login?return=" + url.QueryEscape(ret) + "&reason=" + url.QueryEscape(loginReasonExpired)
		}
		return "/login?" + encoded
	}
	return "/login"
}

func (s *Server) loginRedirectURL(r *http.Request, returnPath string) string {
	reason := ""
	if s.requestHasSessionCookie(r) && !s.requestHasBearer(r) {
		reason = loginReasonExpired
	}
	return loginURLReason(returnPath, reason)
}

// clearReturnOnRedirect drops gatedock_return once SSO finishes with a redirect.
type clearReturnOnRedirect struct {
	http.ResponseWriter
	secure  bool
	cleared bool
}

func (c *clearReturnOnRedirect) WriteHeader(code int) {
	if !c.cleared && code >= 300 && code < 400 {
		clearReturnCookie(c.ResponseWriter, c.secure)
		c.cleared = true
	}
	c.ResponseWriter.WriteHeader(code)
}

func (c *clearReturnOnRedirect) Write(b []byte) (int, error) {
	if !c.cleared {
		c.WriteHeader(http.StatusOK)
	}
	return c.ResponseWriter.Write(b)
}
