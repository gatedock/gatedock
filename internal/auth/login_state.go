package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

const maxSignedReturnState = 512

// SignReturnState HMAC-protects a login-state id and return path for OIDC
// state or SAML RelayState. Oversized blobs drop the return path and keep
// the id so CSRF tracking still works, landing on /.
func SignReturnState(key []byte, id, returnPath string) (string, error) {
	if len(key) == 0 {
		return "", fmt.Errorf("login state key missing")
	}
	if strings.TrimSpace(id) == "" || strings.Contains(id, ".") {
		return "", fmt.Errorf("invalid login state id")
	}
	ret := SafeReturnPath(returnPath)
	out := encodeReturnState(key, id, ret)
	if len(out) > maxSignedReturnState {
		out = encodeReturnState(key, id, "/")
	}
	if len(out) > maxSignedReturnState {
		return "", fmt.Errorf("signed login state exceeds %d bytes", maxSignedReturnState)
	}
	return out, nil
}

// VerifyReturnState checks the HMAC and returns the embedded id and a
// SafeReturnPath-validated return path.
func VerifyReturnState(key []byte, blob string) (id, returnPath string, ok bool) {
	if len(key) == 0 {
		return "", "/", false
	}
	parts := strings.Split(blob, ".")
	if len(parts) != 3 {
		return "", "/", false
	}
	id, retEnc, macEnc := parts[0], parts[1], parts[2]
	if id == "" {
		return "", "/", false
	}
	want := encodeReturnStateMAC(key, id, retEnc)
	got, err := base64.RawURLEncoding.DecodeString(macEnc)
	if err != nil || !hmac.Equal(want, got) {
		return "", "/", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(retEnc)
	if err != nil {
		return "", "/", false
	}
	return id, SafeReturnPath(string(raw)), true
}

func encodeReturnState(key []byte, id, returnPath string) string {
	retEnc := base64.RawURLEncoding.EncodeToString([]byte(returnPath))
	mac := encodeReturnStateMAC(key, id, retEnc)
	return id + "." + retEnc + "." + base64.RawURLEncoding.EncodeToString(mac)
}

func encodeReturnStateMAC(key []byte, id, retEnc string) []byte {
	m := hmac.New(sha256.New, key)
	_, _ = m.Write([]byte(id))
	_, _ = m.Write([]byte{0})
	_, _ = m.Write([]byte(retEnc))
	return m.Sum(nil)
}

func randomStateKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	return key, nil
}
