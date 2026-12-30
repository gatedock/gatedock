package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/config"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/sqlite"
	"github.com/golang-jwt/jwt/v5"
)

type fakeOIDC struct {
	t          *testing.T
	server     *httptest.Server
	key        *rsa.PrivateKey
	kid        string
	clientID   string
	secret     string
	mu         sync.Mutex
	authCodes  map[string]fakeAuthCode
	accessToks map[string]string
}

type fakeAuthCode struct {
	Sub             string
	Nonce           string
	CodeChallenge   string
	ChallengeMethod string
	RedirectURI     string
	Email           string
	Name            string
	Groups          []string
	Affiliation     string
}

func startFakeOIDC(t *testing.T, clientID, secret string) *fakeOIDC {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeOIDC{
		t:          t,
		key:        key,
		kid:        "test-key",
		clientID:   clientID,
		secret:     secret,
		authCodes:  map[string]fakeAuthCode{},
		accessToks: map[string]string{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", f.handleDiscovery)
	mux.HandleFunc("/jwks", f.handleJWKS)
	mux.HandleFunc("/authorize", f.handleAuthorize)
	mux.HandleFunc("/token", f.handleToken)
	mux.HandleFunc("/userinfo", f.handleUserInfo)
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeOIDC) issuer() string { return f.server.URL }

func (f *fakeOIDC) handleDiscovery(w http.ResponseWriter, r *http.Request) {
	writeOIDCJSON(w, map[string]any{
		"issuer":                                f.issuer(),
		"authorization_endpoint":                f.issuer() + "/authorize",
		"token_endpoint":                        f.issuer() + "/token",
		"userinfo_endpoint":                     f.issuer() + "/userinfo",
		"jwks_uri":                              f.issuer() + "/jwks",
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"code_challenge_methods_supported":      []string{"S256"},
	})
}

func (f *fakeOIDC) handleJWKS(w http.ResponseWriter, r *http.Request) {
	n := base64.RawURLEncoding.EncodeToString(f.key.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(bigEndianInt(f.key.E))
	writeOIDCJSON(w, map[string]any{
		"keys": []map[string]string{{
			"kty": "RSA", "kid": f.kid, "use": "sig", "alg": "RS256", "n": n, "e": e,
		}},
	})
}

func bigEndianInt(v int) []byte {
	if v == 0 {
		return []byte{0}
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte(v & 0xff)}, b...)
		v >>= 8
	}
	return b
}

func (f *fakeOIDC) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("client_id") != f.clientID {
		http.Error(w, "bad client", 400)
		return
	}
	if q.Get("response_type") != "code" {
		http.Error(w, "bad response_type", 400)
		return
	}
	redirectURI := q.Get("redirect_uri")
	state := q.Get("state")
	nonce := q.Get("nonce")
	challenge := q.Get("code_challenge")
	method := q.Get("code_challenge_method")
	if redirectURI == "" || state == "" || challenge == "" || method != "S256" {
		http.Error(w, "missing pkce/state", 400)
		return
	}
	code := "code-" + randomOIDCHex(8)
	f.mu.Lock()
	f.authCodes[code] = fakeAuthCode{
		Sub:             "user-sub-1",
		Nonce:           nonce,
		CodeChallenge:   challenge,
		ChallengeMethod: method,
		RedirectURI:     redirectURI,
		Email:           "alice@example.edu",
		Name:            "Alice Example",
		Groups:          []string{"employee"},
		Affiliation:     "staff",
	}
	f.mu.Unlock()
	u, err := url.Parse(redirectURI)
	if err != nil {
		http.Error(w, "bad redirect", 400)
		return
	}
	qq := u.Query()
	qq.Set("code", code)
	qq.Set("state", state)
	u.RawQuery = qq.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (f *fakeOIDC) handleToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "form", 400)
		return
	}
	id, secret, ok := r.BasicAuth()
	if !ok {
		id, secret = r.Form.Get("client_id"), r.Form.Get("client_secret")
	}
	if id != f.clientID || secret != f.secret {
		http.Error(w, "unauthorized", 401)
		return
	}
	code := r.Form.Get("code")
	verifier := r.Form.Get("code_verifier")
	redirectURI := r.Form.Get("redirect_uri")
	f.mu.Lock()
	ac, ok := f.authCodes[code]
	if ok {
		delete(f.authCodes, code)
	}
	f.mu.Unlock()
	if !ok {
		http.Error(w, "bad code", 400)
		return
	}
	if redirectURI != ac.RedirectURI {
		http.Error(w, "redirect mismatch", 400)
		return
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if challenge != ac.CodeChallenge {
		http.Error(w, "pkce failed", 400)
		return
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"iss":         f.issuer(),
		"sub":         ac.Sub,
		"aud":         f.clientID,
		"exp":         now.Add(time.Hour).Unix(),
		"iat":         now.Unix(),
		"nonce":       ac.Nonce,
		"email":       ac.Email,
		"name":        ac.Name,
		"groups":      ac.Groups,
		"affiliation": ac.Affiliation,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = f.kid
	idToken, err := tok.SignedString(f.key)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	access := "access-" + randomOIDCHex(8)
	f.mu.Lock()
	f.accessToks[access] = ac.Sub
	f.mu.Unlock()
	writeOIDCJSON(w, map[string]any{
		"access_token": access,
		"token_type":   "Bearer",
		"expires_in":   3600,
		"id_token":     idToken,
	})
}

func (f *fakeOIDC) handleUserInfo(w http.ResponseWriter, r *http.Request) {
	authz := r.Header.Get("Authorization")
	if !strings.HasPrefix(authz, "Bearer ") {
		http.Error(w, "unauthorized", 401)
		return
	}
	access := strings.TrimPrefix(authz, "Bearer ")
	f.mu.Lock()
	sub, ok := f.accessToks[access]
	f.mu.Unlock()
	if !ok {
		http.Error(w, "unauthorized", 401)
		return
	}
	writeOIDCJSON(w, map[string]any{
		"sub":   sub,
		"email": "alice@example.edu",
		"name":  "Alice Example",
	})
}

func writeOIDCJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func randomOIDCHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

type recordingAuditor struct {
	mu     sync.Mutex
	events []recEvent
}

type recEvent struct {
	Action, UserID, Username, Method string
	Detail                           map[string]string
}

func (a *recordingAuditor) Auth(ctx context.Context, actorUserID, actorUsername, action, method, clientIP string, detail any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ev := recEvent{Action: action, UserID: actorUserID, Username: actorUsername, Method: method}
	if m, ok := detail.(map[string]string); ok {
		ev.Detail = m
	}
	a.events = append(a.events, ev)
}

func (a *recordingAuditor) saw(action, method string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, e := range a.events {
		if e.Action == action && e.Detail["method"] == method {
			return true
		}
	}
	return false
}

func (a *recordingAuditor) sawFailed(reason string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, e := range a.events {
		if e.Action == "login.failed" && e.Detail["deny_reason"] == reason {
			return true
		}
	}
	return false
}

func TestOIDCFullRoundTrip(t *testing.T) {
	const clientID = "gatedock"
	const clientSecret = "s3cret"
	op := startFakeOIDC(t, clientID, clientSecret)

	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })

	sessions := &auth.SessionManager{
		Store: st, IAM: &iam.Service{Store: st},
		CookieName: "gatedock_session", MaxTTL: time.Hour, IdleTTL: time.Hour,
	}
	audit := &recordingAuditor{}
	provider := &auth.OIDCProvider{
		Cfg: config.OIDCConfig{
			Enabled:      true,
			Issuer:       op.issuer(),
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  "https://gatedock.example/auth/oidc/callback",
			GroupMapping: map[string]string{"employee": "Employee", "staff": "Staff"},
		},
		Sessions:    sessions,
		Provisioner: &auth.Provisioner{Store: st},
		Audit:       audit,
	}
	if err := provider.Init(t.Context()); err != nil {
		t.Fatal(err)
	}

	loginReq := httptest.NewRequest(http.MethodGet, "https://gatedock.example/auth/oidc/login", nil)
	loginRec := httptest.NewRecorder()
	if err := provider.BeginLogin(loginRec, loginReq); err != nil {
		t.Fatal(err)
	}
	if loginRec.Code != http.StatusFound {
		t.Fatalf("begin status=%d body=%s", loginRec.Code, loginRec.Body.String())
	}
	authURL := loginRec.Header().Get("Location")
	if authURL == "" {
		t.Fatal("missing authorize redirect")
	}

	noFollow := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	authRes, err := noFollow.Get(authURL)
	if err != nil {
		t.Fatal(err)
	}
	defer authRes.Body.Close()
	if authRes.StatusCode != http.StatusFound {
		body, _ := io.ReadAll(authRes.Body)
		t.Fatalf("authorize status=%d body=%s", authRes.StatusCode, body)
	}
	cbLoc := authRes.Header.Get("Location")
	cbURL, err := url.Parse(cbLoc)
	if err != nil {
		t.Fatal(err)
	}
	if cbURL.Query().Get("code") == "" || cbURL.Query().Get("state") == "" {
		t.Fatalf("callback missing code/state: %s", cbLoc)
	}

	cbReq := httptest.NewRequest(http.MethodGet, cbLoc, nil)
	cbRec := httptest.NewRecorder()
	provider.HandleCallback(cbRec, cbReq)
	if cbRec.Code != http.StatusFound {
		t.Fatalf("callback status=%d body=%s", cbRec.Code, cbRec.Body.String())
	}
	if loc := cbRec.Header().Get("Location"); loc != "/" {
		t.Fatalf("post-login redirect=%q", loc)
	}
	var sid string
	for _, c := range cbRec.Result().Cookies() {
		if c.Name == "gatedock_session" {
			sid = c.Value
		}
	}
	if sid == "" {
		t.Fatal("missing session cookie")
	}
	sess, err := st.GetSession(t.Context(), sid)
	if err != nil {
		t.Fatal(err)
	}
	user, err := st.GetUser(t.Context(), sess.UserID)
	if err != nil {
		t.Fatal(err)
	}
	issuerURL, _ := url.Parse(op.issuer())
	wantSub := "oidc:" + issuerURL.Host + ":user-sub-1"
	if user.OIDCSubject != wantSub {
		t.Fatalf("subject=%q want %q", user.OIDCSubject, wantSub)
	}
	if user.Email != "alice@example.edu" || user.IsLocal {
		t.Fatalf("%+v", user)
	}
	groups, err := st.ListUserGroups(t.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, g := range groups {
		names[g.Name] = true
	}
	if !names["Employee"] || !names["Staff"] {
		t.Fatalf("groups=%#v", names)
	}
	if !audit.saw("login", "oidc") {
		t.Fatalf("audit events=%#v", audit.events)
	}
}

func TestOIDCCallbackInvalidState(t *testing.T) {
	const clientID = "gatedock"
	const clientSecret = "s3cret"
	op := startFakeOIDC(t, clientID, clientSecret)
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	audit := &recordingAuditor{}
	provider := &auth.OIDCProvider{
		Cfg: config.OIDCConfig{
			Enabled: true, Issuer: op.issuer(), ClientID: clientID, ClientSecret: clientSecret,
			RedirectURL: "https://gatedock.example/auth/oidc/callback",
		},
		Sessions: &auth.SessionManager{
			Store: st, IAM: &iam.Service{Store: st},
			CookieName: "gatedock_session", MaxTTL: time.Hour, IdleTTL: time.Hour,
		},
		Provisioner: &auth.Provisioner{Store: st},
		Audit:       audit,
	}
	if err := provider.Init(t.Context()); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "https://gatedock.example/auth/oidc/callback?code=x&state=nope", nil)
	rec := httptest.NewRecorder()
	provider.HandleCallback(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d", rec.Code)
	}
	if !audit.sawFailed("invalid_state") {
		t.Fatalf("audit=%#v", audit.events)
	}
}

func TestOIDCRoundTripReturnsToOriginalPath(t *testing.T) {
	provider, _ := startOIDCTestProvider(t)
	assertOIDCReturn(t, provider, "/apps/audit/?tab=recent", "/apps/audit/?tab=recent")
}

func TestOIDCTamperedStateRejected(t *testing.T) {
	provider, _ := startOIDCTestProvider(t)
	loginReq := httptest.NewRequest(http.MethodGet, "https://gatedock.example/auth/oidc/login?return=%2Fapps%2Faudit%2F", nil)
	loginRec := httptest.NewRecorder()
	if err := provider.BeginLogin(loginRec, loginReq); err != nil {
		t.Fatal(err)
	}
	authURL := loginRec.Header().Get("Location")
	noFollow := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	authRes, err := noFollow.Get(authURL)
	if err != nil {
		t.Fatal(err)
	}
	defer authRes.Body.Close()
	cbLoc := authRes.Header.Get("Location")
	cbURL, err := url.Parse(cbLoc)
	if err != nil {
		t.Fatal(err)
	}
	q := cbURL.Query()
	state := q.Get("state")
	if state == "" {
		t.Fatal("missing state")
	}
	q.Set("state", state[:len(state)-2]+"zz")
	cbURL.RawQuery = q.Encode()

	cbReq := httptest.NewRequest(http.MethodGet, cbURL.String(), nil)
	cbRec := httptest.NewRecorder()
	provider.HandleCallback(cbRec, cbReq)
	if cbRec.Code != http.StatusForbidden {
		t.Fatalf("tampered state status=%d loc=%q", cbRec.Code, cbRec.Header().Get("Location"))
	}
	if loc := cbRec.Header().Get("Location"); loc != "" && loc != "/" {
		t.Fatalf("tampered state redirected to %q", loc)
	}
}

func TestOIDCParallelReturnsStayIndependent(t *testing.T) {
	provider, _ := startOIDCTestProvider(t)
	assertOIDCReturn(t, provider, "/apps/audit/", "/apps/audit/")
	assertOIDCReturn(t, provider, "/apps/iam/", "/apps/iam/")
}

func startOIDCTestProvider(t *testing.T) (*auth.OIDCProvider, *fakeOIDC) {
	t.Helper()
	const clientID = "gatedock"
	const clientSecret = "s3cret"
	op := startFakeOIDC(t, clientID, clientSecret)
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	provider := &auth.OIDCProvider{
		Cfg: config.OIDCConfig{
			Enabled: true, Issuer: op.issuer(), ClientID: clientID, ClientSecret: clientSecret,
			RedirectURL: "https://gatedock.example/auth/oidc/callback",
		},
		Sessions: &auth.SessionManager{
			Store: st, IAM: &iam.Service{Store: st},
			CookieName: "gatedock_session", MaxTTL: time.Hour, IdleTTL: time.Hour,
		},
		Provisioner: &auth.Provisioner{Store: st},
		StateKey:    []byte("0123456789abcdef0123456789abcdef"),
	}
	if err := provider.Init(t.Context()); err != nil {
		t.Fatal(err)
	}
	return provider, op
}

func assertOIDCReturn(t *testing.T, provider *auth.OIDCProvider, ret, want string) {
	t.Helper()
	loginReq := httptest.NewRequest(http.MethodGet, "https://gatedock.example/auth/oidc/login?return="+url.QueryEscape(ret), nil)
	loginRec := httptest.NewRecorder()
	if err := provider.BeginLogin(loginRec, loginReq); err != nil {
		t.Fatal(err)
	}
	authURL := loginRec.Header().Get("Location")
	noFollow := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	authRes, err := noFollow.Get(authURL)
	if err != nil {
		t.Fatal(err)
	}
	defer authRes.Body.Close()
	cbLoc := authRes.Header.Get("Location")
	cbReq := httptest.NewRequest(http.MethodGet, cbLoc, nil)
	cbRec := httptest.NewRecorder()
	provider.HandleCallback(cbRec, cbReq)
	if cbRec.Code != http.StatusFound {
		t.Fatalf("callback status=%d body=%s", cbRec.Code, cbRec.Body.String())
	}
	if loc := cbRec.Header().Get("Location"); loc != want {
		t.Fatalf("post-login redirect=%q want %q", loc, want)
	}
}
