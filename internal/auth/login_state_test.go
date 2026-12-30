package auth

import (
	"strings"
	"testing"
)

func TestSignAndVerifyReturnState(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	blob, err := SignReturnState(key, "abc123", "/apps/audit/?tab=recent")
	if err != nil {
		t.Fatal(err)
	}
	id, ret, ok := VerifyReturnState(key, blob)
	if !ok || id != "abc123" || ret != "/apps/audit/?tab=recent" {
		t.Fatalf("verify id=%q ret=%q ok=%v", id, ret, ok)
	}

	tampered := blob[:len(blob)-2] + "xx"
	if _, _, ok := VerifyReturnState(key, tampered); ok {
		t.Fatal("tampered state verified")
	}

	evil, err := SignReturnState(key, "abc123", "https://evil.example/")
	if err != nil {
		t.Fatal(err)
	}
	_, ret, ok = VerifyReturnState(key, evil)
	if !ok || ret != "/" {
		t.Fatalf("open redirect survived signing: ok=%v ret=%q", ok, ret)
	}

	long := "/" + strings.Repeat("a", 600)
	packed, err := SignReturnState(key, "abc123", long)
	if err != nil {
		t.Fatal(err)
	}
	if len(packed) > maxSignedReturnState {
		t.Fatalf("packed length %d", len(packed))
	}
	_, ret, ok = VerifyReturnState(key, packed)
	if !ok || ret != "/" {
		t.Fatalf("oversized return: ok=%v ret=%q", ok, ret)
	}
}
