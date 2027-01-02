// Package assertion signs and verifies short-lived GateDock identity JWTs.
package assertion

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const TTL = 60 * time.Second

// Claims carried in X-GateDock-Assertion.
// Wire names follow JWT/OIDC where a standard claim fits; GateDock-specific
// claims use the gd_ prefix. Go field names stay as the in-process API.
// RequestID is not a JWT claim: Sign copies it into jti.
type Claims struct {
	UserID        string `json:"sub,omitempty"`
	Username      string `json:"preferred_username"`
	Email         string `json:"email,omitempty"`
	Name          string `json:"name"`
	CallerType    string `json:"gd_caller_type"`
	PrincipalType string `json:"gd_principal_type,omitempty"`
	Authenticated bool   `json:"gd_authenticated"`
	RequestID     string `json:"-"`
	Purpose       string `json:"gd_purpose,omitempty"`
	jwt.RegisteredClaims
}

const (
	CallerGateway    = "gateway"
	CallerAnonymous  = "anonymous"
	PurposeDiscovery = "discovery"
)

// publishedKey is one Ed25519 assertion key in the JWKS.
type publishedKey struct {
	priv ed25519.PrivateKey
	pub  ed25519.PublicKey
	kid  string
}

// Signer holds the current signing key and any pre-published or grace-period keys.
type Signer struct {
	mu            sync.RWMutex
	issuer        string
	current       publishedKey
	next          *publishedKey
	previous      *publishedKey
	loginStateKey []byte
	pinned        bool
	rotator       *Rotator
}

const (
	metaAssertionKey  = "assertion_ed25519"
	metaAssertionSet  = "assertion_keyset"
	metaLoginStateKey = "login_state_hmac"
)

// KeyStore persists shared Gateway metadata used for assertion keys.
type KeyStore interface {
	GetMeta(ctx context.Context, key string) (string, error)
	EnsureMeta(ctx context.Context, key, value string) (string, error)
	CompareAndSwapMeta(ctx context.Context, key, oldValue, newValue string) (bool, error)
}

// NewSigner creates a new Ed25519 signer with a freshly generated key.
func NewSigner(issuer string) (*Signer, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return NewSignerFromKey(issuer, priv)
}

// NewSignerFromKey builds a signer from an existing Ed25519 private key.
func NewSignerFromKey(issuer string, priv ed25519.PrivateKey) (*Signer, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid ed25519 private key length")
	}
	pub := priv.Public().(ed25519.PublicKey)
	kid := kidFor(pub)
	return &Signer{current: publishedKey{priv: priv, pub: pub, kid: kid}, issuer: issuer}, nil
}

func kidFor(pub ed25519.PublicKey) string {
	return base64.RawURLEncoding.EncodeToString(pub[:8])
}

func keyFromPrivate(priv ed25519.PrivateKey) (publishedKey, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return publishedKey{}, fmt.Errorf("invalid ed25519 private key length")
	}
	pub := priv.Public().(ed25519.PublicKey)
	return publishedKey{priv: priv, pub: pub, kid: kidFor(pub)}, nil
}

// LoadOrCreateSigner loads a shared key from config, then the store, or generates one.
// Config/file keys win so Kubernetes replicas can mount the same Secret.
// When no key is configured, generated keys are stored in the database so
// restarts and additional pods reuse the same set. Single-node SQLite keeps
// working with no extra setup. Auto-rotation uses the default schedule.
func LoadOrCreateSigner(ctx context.Context, issuer, keyMaterial, keyFile string, ks KeyStore) (*Signer, error) {
	return Open(ctx, Options{
		Issuer:      issuer,
		KeyMaterial: keyMaterial,
		KeyFile:     keyFile,
		Store:       ks,
	})
}

// ParsePrivateKey accepts a PKCS#8 PEM block or base64-encoded Ed25519 key bytes.
func ParsePrivateKey(raw string) (ed25519.PrivateKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty assertion key")
	}
	if block, _ := pem.Decode([]byte(raw)); block != nil {
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("assertion key PEM: %w", err)
		}
		priv, ok := key.(ed25519.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("assertion key PEM is not Ed25519")
		}
		return priv, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		decoded, err = base64.RawURLEncoding.DecodeString(raw)
	}
	if err != nil {
		return nil, fmt.Errorf("assertion key: expected PEM or base64")
	}
	switch len(decoded) {
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(decoded), nil
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(decoded), nil
	default:
		return nil, fmt.Errorf("assertion key: invalid length %d", len(decoded))
	}
}

// EncodePrivateKey returns a PKCS#8 PEM encoding of priv.
func EncodePrivateKey(priv ed25519.PrivateKey) (string, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), nil
}

// NormalizeBaseURL canonicalizes a Docked App registered base URL for aud.
// Scheme and host are lowercased, the default port (80/443) is dropped, the
// path is kept, and a trailing slash is removed.
func NormalizeBaseURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return strings.TrimRight(raw, "/")
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}
	var hostport string
	switch {
	case port != "":
		hostport = net.JoinHostPort(host, port)
	case strings.Contains(host, ":"):
		hostport = "[" + host + "]"
	default:
		hostport = host
	}
	path := strings.TrimRight(u.EscapedPath(), "/")
	return scheme + "://" + hostport + path
}

// AppAudience is the two-value aud used on discovery and user assertions:
// the Docked App instance id and the normalized registered base URL.
func AppAudience(appID, baseURL string) []string {
	aud := make([]string, 0, 2)
	if id := strings.TrimSpace(appID); id != "" {
		aud = append(aud, id)
	}
	if n := NormalizeBaseURL(baseURL); n != "" && n != appID {
		aud = append(aud, n)
	}
	return aud
}

// AudienceContains reports whether aud includes expected.
func AudienceContains(aud []string, expected string) bool {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		return false
	}
	for _, v := range aud {
		if v == expected {
			return true
		}
	}
	return false
}

func newJTI() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// Sign creates a 60s audience-scoped assertion JWT.
// aud is typically AppAudience(appID, baseURL).
func (s *Signer) Sign(aud []string, c Claims) (string, error) {
	if len(aud) == 0 {
		return "", fmt.Errorf("audience required")
	}
	now := time.Now().UTC()
	jti := c.RequestID
	if jti == "" {
		jti = c.ID
	}
	if jti == "" {
		jti = newJTI()
	}
	c.RequestID = jti
	subject := strings.TrimSpace(c.UserID)
	if subject == "" {
		subject = strings.TrimSpace(c.Subject)
	}
	// Anonymous callers have no principal id; omit sub rather than emit a placeholder.
	if c.CallerType == CallerAnonymous || subject == CallerAnonymous {
		subject = ""
	}
	c.UserID = subject
	c.RegisteredClaims = jwt.RegisteredClaims{
		Issuer:    s.issuer,
		Subject:   subject,
		Audience:  aud,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TTL)),
		ID:        jti,
	}
	token := jwt.NewWithClaims(&jwt.SigningMethodEd25519{}, c)
	s.mu.RLock()
	defer s.mu.RUnlock()
	token.Header["kid"] = s.current.kid
	return token.SignedString(s.current.priv)
}

// SignDiscovery creates a Gateway discovery assertion for one Docked App.
// It carries gd_caller_type=gateway and gd_purpose=discovery, with no user claims.
func (s *Signer) SignDiscovery(appID, baseURL string) (string, error) {
	return s.Sign(AppAudience(appID, baseURL), Claims{
		CallerType: CallerGateway,
		Purpose:    PurposeDiscovery,
	})
}

func jwkFromPub(kid string, pub ed25519.PublicKey) map[string]any {
	return map[string]any{
		"kty": "OKP",
		"crv": "Ed25519",
		"x":   base64.RawURLEncoding.EncodeToString(pub),
		"kid": kid,
		"alg": "EdDSA",
		"use": "sig",
	}
}

// JWKS returns the public key set for /.well-known/jwks.json.
// The set includes the current signing key and, when present, the
// pre-published next key and the previous key still inside its grace period.
func (s *Signer) JWKS() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := []map[string]any{jwkFromPub(s.current.kid, s.current.pub)}
	if s.next != nil {
		keys = append(keys, jwkFromPub(s.next.kid, s.next.pub))
	}
	if s.previous != nil {
		keys = append(keys, jwkFromPub(s.previous.kid, s.previous.pub))
	}
	return map[string]any{"keys": keys}
}

// PublicKey returns the current public key.
func (s *Signer) PublicKey() ed25519.PublicKey {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current.pub
}

// Kid returns the current signing key id.
func (s *Signer) Kid() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current.kid
}

// LoginStateKey returns a shared HMAC key for OIDC state and SAML RelayState.
// Auto-rotated deployments persist a dedicated key so signing-key rotation
// does not invalidate in-flight logins. Pinned and ephemeral signers derive
// the MAC key from the assertion private key.
func (s *Signer) LoginStateKey() []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.loginStateKey) > 0 {
		out := make([]byte, len(s.loginStateKey))
		copy(out, s.loginStateKey)
		return out
	}
	sum := sha256.Sum256(append([]byte("gatedock.login-state.v1\x00"), s.current.priv...))
	return sum[:]
}

// Pinned reports whether the signer uses an operator-managed assertion key.
func (s *Signer) Pinned() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pinned
}

// Verify checks a JWT against a JWKS document and expected audience.
// The token is accepted when aud contains expectedAud (string or array).
func Verify(tokenString string, jwksJSON []byte, expectedAud string) (*Claims, error) {
	var jwks struct {
		Keys []struct {
			Kty string `json:"kty"`
			Crv string `json:"crv"`
			X   string `json:"x"`
			Kid string `json:"kid"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(jwksJSON, &jwks); err != nil {
		return nil, err
	}
	if len(jwks.Keys) == 0 {
		return nil, fmt.Errorf("empty jwks")
	}
	kid := tokenKID(tokenString)
	pub, err := jwksPublicKey(jwks.Keys, kid)
	if err != nil {
		return nil, err
	}

	tok, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != "EdDSA" {
			return nil, fmt.Errorf("unexpected alg %s", t.Method.Alg())
		}
		return pub, nil
	}, jwt.WithAudience(expectedAud))
	if err != nil {
		return nil, err
	}
	claims, ok := tok.Claims.(*Claims)
	if !ok || !tok.Valid {
		return nil, fmt.Errorf("invalid claims")
	}
	if expectedAud != "" && !AudienceContains(claims.Audience, expectedAud) {
		return nil, fmt.Errorf("audience does not contain %q", expectedAud)
	}
	if claims.UserID == "" {
		claims.UserID = claims.Subject
	}
	if claims.RequestID == "" {
		claims.RequestID = claims.ID
	}
	return claims, nil
}

// VerifyCallerApp checks an assertion presented on behalf of a Docked App
// (for example X-GateDock-On-Behalf-Of). The audience must include the
// calling app id so a token minted for another app cannot be replayed.
func VerifyCallerApp(tokenString string, jwksJSON []byte, callingAppID string) (*Claims, error) {
	return Verify(tokenString, jwksJSON, callingAppID)
}

func tokenKID(tokenString string) string {
	parts := strings.Split(tokenString, ".")
	if len(parts) < 2 {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return ""
	}
	var hdr struct {
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(raw, &hdr); err != nil {
		return ""
	}
	return hdr.Kid
}

func jwksPublicKey(keys []struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Kid string `json:"kid"`
}, kid string) (ed25519.PublicKey, error) {
	try := func(x string) (ed25519.PublicKey, error) {
		pubBytes, err := base64.RawURLEncoding.DecodeString(x)
		if err != nil {
			return nil, err
		}
		if len(pubBytes) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("invalid ed25519 key length")
		}
		return ed25519.PublicKey(pubBytes), nil
	}
	if kid != "" {
		for _, k := range keys {
			if k.Kid == kid {
				return try(k.X)
			}
		}
		return nil, fmt.Errorf("unknown kid %q", kid)
	}
	return try(keys[0].X)
}
