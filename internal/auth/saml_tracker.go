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
	Key   []byte
}

func (t dbSAMLRequestTracker) TrackRequest(w http.ResponseWriter, r *http.Request, samlRequestID string) (string, error) {
	if t.Store == nil {
		return "", fmt.Errorf("SAML request tracker missing store")
	}
	index, err := randomURLString(32)
	if err != nil {
		return "", err
	}
	ret := samlReturnURI(r)
	tracked := samlsp.TrackedRequest{
		Index:         index,
		SAMLRequestID: samlRequestID,
		URI:           ret,
	}
	payload, err := json.Marshal(tracked)
	if err != nil {
		return "", err
	}
	if err := t.Store.PutLoginState(r.Context(), index, samlLoginKind, string(payload), time.Now().Add(samlLoginTTL)); err != nil {
		return "", err
	}
	relay, err := SignReturnState(t.Key, index, ret)
	if err != nil {
		return "", err
	}
	return relay, nil
}

func (t dbSAMLRequestTracker) StopTrackingRequest(w http.ResponseWriter, r *http.Request, index string) error {
	if t.Store == nil {
		return fmt.Errorf("SAML request tracker missing store")
	}
	id, _, ok := VerifyReturnState(t.Key, index)
	if !ok {
		return fmt.Errorf("SAML RelayState mismatch")
	}
	return t.Store.DeleteLoginState(r.Context(), id)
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
		tr.URI = SafeReturnPath(tr.URI)
		out = append(out, tr)
	}
	return out
}

func (t dbSAMLRequestTracker) GetTrackedRequest(r *http.Request, index string) (*samlsp.TrackedRequest, error) {
	if t.Store == nil {
		return nil, fmt.Errorf("SAML request tracker missing store")
	}
	id, ret, ok := VerifyReturnState(t.Key, index)
	if !ok {
		return nil, fmt.Errorf("SAML RelayState mismatch")
	}
	st, err := t.Store.GetLoginState(r.Context(), id)
	if err != nil {
		return nil, err
	}
	var tr samlsp.TrackedRequest
	if err := json.Unmarshal([]byte(st.Payload), &tr); err != nil {
		return nil, err
	}
	tr.Index = st.ID
	tr.URI = SafeReturnPath(ret)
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
			return SafeReturnPath(ret)
		}
		return "/"
	}
	return SafeReturnPath(r.URL.RequestURI())
}

// samlLoginReturn reads the signed RelayState return path from an ACS request.
func samlLoginReturn(r *http.Request, key []byte) string {
	if r == nil {
		return "/"
	}
	relay := strings.TrimSpace(r.FormValue("RelayState"))
	if relay == "" {
		return "/"
	}
	_, ret, ok := VerifyReturnState(key, relay)
	if !ok {
		return "/"
	}
	return SafeReturnPath(ret)
}
