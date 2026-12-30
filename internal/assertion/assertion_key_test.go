package assertion

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"sync"
	"testing"
)

type memKeys struct {
	mu sync.Mutex
	v  map[string]string
}

func (m *memKeys) init() {
	if m.v == nil {
		m.v = map[string]string{}
	}
}

func (m *memKeys) GetMeta(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.init()
	v, ok := m.v[key]
	if !ok {
		return "", errMetaMissing
	}
	return v, nil
}

func (m *memKeys) EnsureMeta(_ context.Context, key, value string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.init()
	if existing, ok := m.v[key]; ok {
		return existing, nil
	}
	m.v[key] = value
	return value, nil
}

func (m *memKeys) CompareAndSwapMeta(_ context.Context, key, oldValue, newValue string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.init()
	if m.v[key] != oldValue {
		return false, nil
	}
	m.v[key] = newValue
	return true, nil
}

var errMetaMissing = errString("meta not found")

type errString string

func (e errString) Error() string { return string(e) }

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
	ks := &memKeys{}
	s, err := LoadOrCreateSigner(context.Background(), "https://gatedock.example", pemKey, "", ks)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Pinned() {
		t.Fatal("config key should pin the signer")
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
	if _, err := ks.GetMeta(context.Background(), metaAssertionSet); err == nil {
		t.Fatal("pinned key should not write a rotating keyset")
	}
}
