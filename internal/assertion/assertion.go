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
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const TTL = 60 * time.Second

// Claims carried in X-GateDock-Assertion.
type Claims struct {
	UserID        string `json:"uid"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	CallerType    string `json:"caller_type"`
	PrincipalType string `json:"principal_type,omitempty"`
	Authenticated bool   `json:"authenticated"`
	RequestID     string `json:"request_id"`
	Purpose       string `json:"purpose,omitempty"`
	jwt.RegisteredClaims
}

const (
	CallerGateway    = "gateway"
	PurposeDiscovery = "discovery"
)

// Signer holds an Ed25519 keypair and publishes JWKS.
type Signer struct {
	mu     sync.RWMutex
	priv   ed25519.PrivateKey
	pub    ed25519.PublicKey
	kid    string
	issuer string
}

const metaAssertionKey = "assertion_ed25519"

// KeyStore persists the shared assertion signing key.
type KeyStore interface {
	EnsureMeta(ctx context.Context, key, value string) (string, error)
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
	kid := base64.RawURLEncoding.EncodeToString(pub[:8])
	return &Signer{priv: priv, pub: pub, kid: kid, issuer: issuer}, nil
}

// LoadOrCreateSigner loads a shared key from config, then the store, or generates one.
// Config/file keys win so Kubernetes replicas can mount the same Secret.
// When no key is configured, the generated key is stored in the database so
// restarts and additional pods reuse it. Single-node SQLite keeps working with no extra setup.
func LoadOrCreateSigner(ctx context.Context, issuer, keyMaterial, keyFile string, ks KeyStore) (*Signer, error) {
	raw := strings.TrimSpace(keyMaterial)
	if raw == "" && strings.TrimSpace(keyFile) != "" {
		data, err := os.ReadFile(keyFile)
		if err != nil {
			return nil, fmt.Errorf("assertion_key_file: %w", err)
		}
		raw = strings.TrimSpace(string(data))
	}
	if raw != "" {
		priv, err := ParsePrivateKey(raw)
		if err != nil {
			return nil, err
		}
		return NewSignerFromKey(issuer, priv)
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	encoded, err := EncodePrivateKey(priv)
	if err != nil {
		return nil, err
	}
	if ks != nil {
		stored, err := ks.EnsureMeta(ctx, metaAssertionKey, encoded)
		if err != nil {
			return nil, err
		}
		priv, err = ParsePrivateKey(stored)
		if err != nil {
			return nil, err
		}
	}
	return NewSignerFromKey(issuer, priv)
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
		jti = newJTI()
	}
	c.RegisteredClaims = jwt.RegisteredClaims{
		Issuer:    s.issuer,
		Audience:  aud,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TTL)),
		ID:        jti,
	}
	token := jwt.NewWithClaims(&jwt.SigningMethodEd25519{}, c)
	token.Header["kid"] = s.kid
	s.mu.RLock()
	defer s.mu.RUnlock()
	return token.SignedString(s.priv)
}

// SignDiscovery creates a Gateway discovery assertion for one Docked App.
// It carries caller_type=gateway and purpose=discovery, with no user claims.
func (s *Signer) SignDiscovery(appID, baseURL string) (string, error) {
	return s.Sign(AppAudience(appID, baseURL), Claims{
		CallerType: CallerGateway,
		Purpose:    PurposeDiscovery,
	})
}

// JWKS returns the public key set for /.well-known/jwks.json.
func (s *Signer) JWKS() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x := base64.RawURLEncoding.EncodeToString(s.pub)
	return map[string]any{
		"keys": []map[string]any{{
			"kty": "OKP",
			"crv": "Ed25519",
			"x":   x,
			"kid": s.kid,
			"alg": "EdDSA",
			"use": "sig",
		}},
	}
}

// PublicKey returns the current public key.
func (s *Signer) PublicKey() ed25519.PublicKey {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pub
}

// Kid returns the key id.
func (s *Signer) Kid() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.kid
}

// LoginStateKey derives a shared HMAC key for OIDC state and SAML RelayState.
// Replicas that share the assertion signing key also share this MAC key.
func (s *Signer) LoginStateKey() []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sum := sha256.Sum256(append([]byte("gatedock.login-state.v1\x00"), s.priv...))
	return sum[:]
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
	pubBytes, err := base64.RawURLEncoding.DecodeString(jwks.Keys[0].X)
	if err != nil {
		return nil, err
	}
	if len(pubBytes) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid ed25519 key length")
	}
	pub := ed25519.PublicKey(pubBytes)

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
	return claims, nil
}

// VerifyCallerApp checks an assertion presented on behalf of a Docked App
// (for example X-GateDock-On-Behalf-Of). The audience must include the
// calling app id so a token minted for another app cannot be replayed.
func VerifyCallerApp(tokenString string, jwksJSON []byte, callingAppID string) (*Claims, error) {
	return Verify(tokenString, jwksJSON, callingAppID)
}
