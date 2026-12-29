package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/crewjam/saml/samlsp"
	"github.com/gatedock/gatedock/internal/store"
)

const samlLoginKind = "saml"
const samlLoginTTL = 10 * time.Minute

// dbSAMLRequestTracker stores SAML request IDs in the shared database so any
// Gateway pod can complete ACS after the IdP POST.
type dbSAMLRequestTracker struct {
	Store store.Store
}

func (t dbSAMLRequestTracker) TrackRequest(w http.ResponseWriter, r *http.Request, samlRequestID string) (string, error) {
	if t.Store == nil {
		return "", fmt.Errorf("SAML request tracker missing store")
	}
	index, err := randomURLString(32)
	if err != nil {
		return "", err
	}
	tracked := samlsp.TrackedRequest{
		Index:         index,
		SAMLRequestID: samlRequestID,
		URI:           samlReturnURI(r),
	}
	payload, err := json.Marshal(tracked)
	if err != nil {
		return "", err
	}
	if err := t.Store.PutLoginState(r.Context(), index, samlLoginKind, string(payload), time.Now().Add(samlLoginTTL)); err != nil {
		return "", err
	}
	return index, nil
}

func (t dbSAMLRequestTracker) StopTrackingRequest(w http.ResponseWriter, r *http.Request, index string) error {
	if t.Store == nil {
		return fmt.Errorf("SAML request tracker missing store")
	}
	return t.Store.DeleteLoginState(r.Context(), index)
}

func (t dbSAMLRequestTracker) GetTrackedRequests(r *http.Request) []samlsp.TrackedRequest {
	if t.Store == nil {
		return nil
	}
	// ACS includes RelayState; look that row up so InResponseTo can be validated.
	if relay := r.FormValue("RelayState"); relay != "" {
		if tr, err := t.GetTrackedRequest(r, relay); err == nil && tr != nil {
			return []samlsp.TrackedRequest{*tr}
		}
	}
	states, err := t.Store.ListLoginStates(r.Context(), samlLoginKind)
	if err != nil {
		return nil
	}
	out := make([]samlsp.TrackedRequest, 0, len(states))
	for _, st := range states {
		var tr samlsp.TrackedRequest
		if json.Unmarshal([]byte(st.Payload), &tr) != nil {
			continue
		}
		tr.Index = st.ID
		out = append(out, tr)
	}
	return out
}

func (t dbSAMLRequestTracker) GetTrackedRequest(r *http.Request, index string) (*samlsp.TrackedRequest, error) {
	if t.Store == nil {
		return nil, fmt.Errorf("SAML request tracker missing store")
	}
	st, err := t.Store.GetLoginState(r.Context(), index)
	if err != nil {
		return nil, err
	}
	var tr samlsp.TrackedRequest
	if err := json.Unmarshal([]byte(st.Payload), &tr); err != nil {
		return nil, err
	}
	tr.Index = st.ID
	return &tr, nil
}

// samlReturnURI is where ACS sends the browser after a successful assertion.
// SP-initiated login starts at /auth/saml/login; storing that path would bounce
// the browser back into another SSO round-trip instead of the Console.
func samlReturnURI(r *http.Request) string {
	if r == nil || r.URL == nil {
		return "/"
	}
	path := r.URL.Path
	if path == "" || path == "/auth/saml/login" || strings.HasSuffix(path, "/auth/saml/login") {
		if ret := strings.TrimSpace(r.URL.Query().Get("return")); ret != "" {
			return samlSafeReturn(ret)
		}
		return "/"
	}
	return r.URL.RequestURI()
}

func samlSafeReturn(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}
	for _, c := range raw {
		if c < 0x20 || c == 0x7f || c == '\\' || c == ' ' || c == '\t' {
			return "/"
		}
	}
	return raw
}
