package assertion

import (
	"encoding/json"
	"testing"
)

func TestNormalizeBaseURL(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"https://calc.internal:8091", "https://calc.internal:8091"},
		{"https://calc.internal:8091/", "https://calc.internal:8091"},
		{"HTTPS://Calc.Internal:443/app/", "https://calc.internal/app"},
		{"http://Calc.Internal:80/my_app/", "http://calc.internal/my_app"},
		{"https://WWW.Example.COM/my_app", "https://www.example.com/my_app"},
		{"http://localhost:8080/", "http://localhost:8080"},
		{"https://[2001:db8::1]:443/app/", "https://[2001:db8::1]/app"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := NormalizeBaseURL(tc.in); got != tc.want {
			t.Errorf("NormalizeBaseURL(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

func TestAppAudience(t *testing.T) {
	got := AppAudience("calc-react", "https://Calc.Internal:443/")
	if len(got) != 2 || got[0] != "calc-react" || got[1] != "https://calc.internal" {
		t.Fatalf("aud=%v", got)
	}
}

func TestVerifyAcceptsAudienceArray(t *testing.T) {
	s, err := NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}
	jwks, err := json.Marshal(s.JWKS())
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.Sign(AppAudience("calc-react", "https://calc.internal:8091"), Claims{
		UserID: "u1", Username: "admin", CallerType: "user", RequestID: "r1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(token, jwks, "calc-react"); err != nil {
		t.Fatalf("app id: %v", err)
	}
	if _, err := Verify(token, jwks, "https://calc.internal:8091"); err != nil {
		t.Fatalf("base url: %v", err)
	}
	if _, err := Verify(token, jwks, "other"); err == nil {
		t.Fatal("expected aud mismatch")
	}
	if _, err := VerifyCallerApp(token, jwks, "calc-react"); err != nil {
		t.Fatalf("calling app: %v", err)
	}
	if _, err := VerifyCallerApp(token, jwks, "other-app"); err == nil {
		t.Fatal("expected calling app audience mismatch")
	}
}

func TestSignDiscoveryClaims(t *testing.T) {
	s, err := NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}
	jwks, err := json.Marshal(s.JWKS())
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.SignDiscovery("calc-php", "http://calc-php:8092/")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := Verify(token, jwks, "calc-php")
	if err != nil {
		t.Fatal(err)
	}
	if claims.CallerType != CallerGateway || claims.Purpose != PurposeDiscovery {
		t.Fatalf("claims=%+v", claims)
	}
	if claims.Username != "" || claims.UserID != "" {
		t.Fatalf("discovery assertion carried user claims: %+v", claims)
	}
	if claims.ID == "" {
		t.Fatal("missing jti")
	}
	if !AudienceContains(claims.Audience, "http://calc-php:8092") {
		t.Fatalf("aud=%v", claims.Audience)
	}
}
