package assertion

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestAssertionClaimSet(t *testing.T) {
	s, err := NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}

	userToken, err := s.Sign(AppAudience("php-demo", "http://php-demo:8088"), Claims{
		UserID: "usr_abc", Username: "admin", Email: "admin@localhost", Name: "Administrator",
		CallerType: "user", PrincipalType: "user", Authenticated: true, RequestID: "d377req",
	})
	if err != nil {
		t.Fatal(err)
	}
	userPayload := decodeJWTPayload(t, userToken)
	assertExactClaimKeys(t, userPayload, []string{
		"sub", "preferred_username", "email", "name",
		"gd_caller_type", "gd_principal_type", "gd_authenticated",
		"iss", "aud", "exp", "iat", "jti",
	})
	if userPayload["sub"] != "usr_abc" {
		t.Fatalf("user sub=%v", userPayload["sub"])
	}
	if userPayload["preferred_username"] != "admin" {
		t.Fatalf("preferred_username=%v", userPayload["preferred_username"])
	}
	if userPayload["jti"] != "d377req" {
		t.Fatalf("jti=%v", userPayload["jti"])
	}
	if _, ok := userPayload["uid"]; ok {
		t.Fatal("uid must not be emitted")
	}

	anonToken, err := s.Sign(AppAudience("php-demo", "http://php-demo:8088"), Claims{
		Username: "anonymous", Name: "Anonymous",
		CallerType: CallerAnonymous, PrincipalType: CallerAnonymous, Authenticated: false, RequestID: "anonreq",
	})
	if err != nil {
		t.Fatal(err)
	}
	anonPayload := decodeJWTPayload(t, anonToken)
	assertExactClaimKeys(t, anonPayload, []string{
		"preferred_username", "name",
		"gd_caller_type", "gd_principal_type", "gd_authenticated",
		"iss", "aud", "exp", "iat", "jti",
	})
	if _, ok := anonPayload["sub"]; ok {
		t.Fatalf("anonymous assertion must omit sub, got %v", anonPayload["sub"])
	}
	if _, ok := anonPayload["email"]; ok {
		t.Fatalf("anonymous assertion must omit empty email, got %v", anonPayload["email"])
	}

	jwks, err := json.Marshal(s.JWKS())
	if err != nil {
		t.Fatal(err)
	}
	userClaims, err := Verify(userToken, jwks, "php-demo")
	if err != nil {
		t.Fatal(err)
	}
	if userClaims.UserID != "usr_abc" || userClaims.Username != "admin" {
		t.Fatalf("verified user claims=%+v", userClaims)
	}
	anonClaims, err := Verify(anonToken, jwks, "php-demo")
	if err != nil {
		t.Fatal(err)
	}
	if anonClaims.UserID != "" {
		t.Fatalf("verified anonymous UserID=%q", anonClaims.UserID)
	}
}

func decodeJWTPayload(t *testing.T, token string) map[string]any {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("malformed jwt")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

func assertExactClaimKeys(t *testing.T, payload map[string]any, want []string) {
	t.Helper()
	forbidden := []string{
		"uid", "username", "request_id",
		"caller_type", "principal_type", "authenticated", "purpose",
	}
	for _, key := range forbidden {
		if _, ok := payload[key]; ok {
			t.Errorf("forbidden claim %q present in %v", key, payload)
		}
	}
	wantSet := map[string]bool{}
	for _, key := range want {
		wantSet[key] = true
		if _, ok := payload[key]; !ok {
			t.Errorf("missing claim %q in %v", key, payload)
		}
	}
	for key := range payload {
		if !wantSet[key] {
			t.Errorf("unexpected claim %q in %v", key, payload)
		}
		if strings.HasPrefix(key, "gd_") {
			continue
		}
		switch key {
		case "sub", "preferred_username", "email", "name", "iss", "aud", "exp", "iat", "jti":
		default:
			t.Errorf("unprefixed custom claim %q", key)
		}
	}
}
