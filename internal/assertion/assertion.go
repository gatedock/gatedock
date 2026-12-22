// Package assertion signs and verifies short-lived GateDock identity JWTs.
package assertion

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const TTL = 60 * time.Second

// Claims carried in X-GateDock-Assertion.
type Claims struct {
	UserID     string `json:"uid"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	CallerType string `json:"caller_type"`
	RequestID  string `json:"request_id"`
	jwt.RegisteredClaims
}

// Signer holds an Ed25519 keypair and publishes JWKS.
type Signer struct {
	mu         sync.RWMutex
	priv       ed25519.PrivateKey
	pub        ed25519.PublicKey
	kid        string
	issuer     string
}

// NewSigner creates a new Ed25519 signer.
func NewSigner(issuer string) (*Signer, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	kid := base64.RawURLEncoding.EncodeToString(pub[:8])
	return &Signer{priv: priv, pub: pub, kid: kid, issuer: issuer}, nil
}

// Sign creates a 60s audience-scoped assertion JWT.
func (s *Signer) Sign(aud string, c Claims) (string, error) {
	now := time.Now().UTC()
	c.RegisteredClaims = jwt.RegisteredClaims{
		Issuer:    s.issuer,
		Audience:  []string{aud},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TTL)),
		ID:        c.RequestID,
	}
	token := jwt.NewWithClaims(&jwt.SigningMethodEd25519{}, c)
	token.Header["kid"] = s.kid
	s.mu.RLock()
	defer s.mu.RUnlock()
	return token.SignedString(s.priv)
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

// Verify checks a JWT against a JWKS document and expected audience.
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
	return claims, nil
}
