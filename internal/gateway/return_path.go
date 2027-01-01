package gateway

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gatedock/gatedock/internal/auth"
)

const legacyReturnCookieName = "gatedock_return"

// SafeReturnPath accepts only a same-origin relative path.
func SafeReturnPath(raw string) string {
	return auth.SafeReturnPath(raw)
}

func returnPathFromRequest(r *http.Request) string {
	if r == nil || r.URL == nil {
		return "/"
	}
	return SafeReturnPath(r.URL.Query().Get("return"))
}

// clearLegacyReturnCookie drops a leftover gatedock_return cookie from
// earlier builds. Return paths now travel only in the query string and SSO
// round-trip parameters.
func clearLegacyReturnCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     legacyReturnCookieName,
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
	loginReasonExpiredMessage = "Your session expired."
	loginContinueLocalMessage = "Sign in to continue where you left off."
	loginContinueSSOMessage   = "Sign in with your organization's account to continue."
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

// loginContinueMessage is the muted follow-up under the expired-session alert.
// Local sign-in keeps the original continue wording. SSO-only deployments render
// the login page and ask the user to pick a provider; there is no IdP redirect
// and no client-side auto-redirect, so the redirecting copy is unused.
func loginContinueMessage(localEnabled, ssoEnabled bool) string {
	if localEnabled {
		return loginContinueLocalMessage
	}
	if ssoEnabled {
		return loginContinueSSOMessage
	}
	return ""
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

// clearLegacyReturnOnRedirect drops a leftover gatedock_return cookie once
// SSO finishes with a redirect.
type clearLegacyReturnOnRedirect struct {
	http.ResponseWriter
	secure  bool
	cleared bool
}

func (c *clearLegacyReturnOnRedirect) WriteHeader(code int) {
	if !c.cleared && code >= 300 && code < 400 {
		clearLegacyReturnCookie(c.ResponseWriter, c.secure)
		c.cleared = true
	}
	c.ResponseWriter.WriteHeader(code)
}

func (c *clearLegacyReturnOnRedirect) Write(b []byte) (int, error) {
	if !c.cleared {
		c.WriteHeader(http.StatusOK)
	}
	return c.ResponseWriter.Write(b)
}
