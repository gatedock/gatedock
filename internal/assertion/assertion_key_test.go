package assertion

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

type memKeys struct {
	v string
}

func (m *memKeys) EnsureMeta(_ context.Context, _, value string) (string, error) {
	if m.v == "" {
		m.v = value
	}
	return m.v, nil
}

func TestLoadOrCreateSignerPersistsGeneratedKey(t *testing.T) {
	ks := &memKeys{}
	a, err := LoadOrCreateSigner(context.Background(), "https://gatedock.example", "", "", ks)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadOrCreateSigner(context.Background(), "https://gatedock.example", "", "", ks)
	if err != nil {
		t.Fatal(err)
	}
	if a.Kid() != b.Kid() {
		t.Fatalf("kid changed across loads: %s vs %s", a.Kid(), b.Kid())
	}
}

func TestLoadOrCreateSignerPrefersConfigKey(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pemKey, err := EncodePrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	ks := &memKeys{v: "should-not-be-used"}
	s, err := LoadOrCreateSigner(context.Background(), "https://gatedock.example", pemKey, "", ks)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParsePrivateKey(pemKey)
	if err != nil {
		t.Fatal(err)
	}
	want, err := NewSignerFromKey("https://gatedock.example", parsed)
	if err != nil {
		t.Fatal(err)
	}
	if s.Kid() != want.Kid() {
		t.Fatalf("kid=%s want %s", s.Kid(), want.Kid())
	}
}
