package assertion

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

func testClock(start time.Time) (*time.Time, func() time.Time) {
	now := start
	return &now, func() time.Time { return now }
}

func openTestSigner(t *testing.T, ks KeyStore, now func() time.Time, kek string) *Signer {
	t.Helper()
	s, err := Open(context.Background(), Options{
		Issuer:      "https://gatedock.example",
		Store:       ks,
		KEKMaterial: kek,
		RotateEvery: 10 * time.Minute,
		Prepublish:  2 * time.Minute,
		Grace:       3 * time.Minute,
		Now:         now,
		Logf:        func(string, ...any) {},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func jwksKids(t *testing.T, s *Signer) []string {
	t.Helper()
	raw, err := json.Marshal(s.JWKS())
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(doc.Keys))
	for _, k := range doc.Keys {
		out = append(out, k.Kid)
	}
	return out
}

func TestRotationTimingAndJWKSPhases(t *testing.T) {
	ks := &memKeys{}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now, clock := testClock(start)
	s := openTestSigner(t, ks, clock, "")

	current := s.Kid()
	if kids := jwksKids(t, s); len(kids) != 1 || kids[0] != current {
		t.Fatalf("initial jwks=%v", kids)
	}

	token, err := s.Sign(AppAudience("calc", "https://calc.example"), Claims{CallerType: "user", RequestID: "r1"})
	if err != nil {
		t.Fatal(err)
	}

	*now = start.Add(8*time.Minute + time.Second) // inside 2m prepublish window of 10m rotation
	if err := s.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	st := s.Status()
	if st.NextKID == "" || st.NextKID == current {
		t.Fatalf("expected pre-published next key, status=%+v", st)
	}
	if s.Kid() != current {
		t.Fatalf("signed with next key before switch: %s", s.Kid())
	}
	kids := jwksKids(t, s)
	if len(kids) != 2 || kids[0] != current || kids[1] != st.NextKID {
		t.Fatalf("prepublish jwks=%v current=%s next=%s", kids, current, st.NextKID)
	}
	jwks, _ := json.Marshal(s.JWKS())
	if _, err := Verify(token, jwks, "calc"); err != nil {
		t.Fatalf("pre-rotation token should still verify: %v", err)
	}

	next := st.NextKID
	*now = start.Add(10*time.Minute + time.Second)
	if err := s.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.Kid() != next {
		t.Fatalf("after switch kid=%s want %s", s.Kid(), next)
	}
	st = s.Status()
	if st.PreviousKID != current || st.NextKID != "" {
		t.Fatalf("grace status=%+v", st)
	}
	kids = jwksKids(t, s)
	if len(kids) != 2 || kids[0] != next || kids[1] != current {
		t.Fatalf("grace jwks=%v", kids)
	}
	jwks, _ = json.Marshal(s.JWKS())
	if _, err := Verify(token, jwks, "calc"); err != nil {
		t.Fatalf("old token should verify during grace: %v", err)
	}
	fresh, err := s.Sign(AppAudience("calc", "https://calc.example"), Claims{CallerType: "user", RequestID: "r2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(fresh, jwks, "calc"); err != nil {
		t.Fatalf("new token: %v", err)
	}

	*now = start.Add(13*time.Minute + 2*time.Second)
	if err := s.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.Status().PreviousKID != "" {
		t.Fatalf("previous key should be retired: %+v", s.Status())
	}
	kids = jwksKids(t, s)
	if len(kids) != 1 || kids[0] != next {
		t.Fatalf("retired jwks=%v", kids)
	}
	jwks, _ = json.Marshal(s.JWKS())
	if _, err := Verify(token, jwks, "calc"); err == nil {
		t.Fatal("retired key should no longer verify the old token")
	}
	if _, err := Verify(fresh, jwks, "calc"); err != nil {
		t.Fatalf("current token after retire: %v", err)
	}
}

func TestEmergencyRotateDropsOldKey(t *testing.T) {
	ks := &memKeys{}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, clock := testClock(start)
	s := openTestSigner(t, ks, clock, "")
	old := s.Kid()
	token, err := s.Sign([]string{"calc"}, Claims{CallerType: "user", RequestID: "e1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EmergencyRotate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.Kid() == old {
		t.Fatal("emergency rotate kept the old kid")
	}
	if s.Status().PreviousKID != "" || s.Status().NextKID != "" {
		t.Fatalf("emergency rotate left extra keys: %+v", s.Status())
	}
	jwks, _ := json.Marshal(s.JWKS())
	if _, err := Verify(token, jwks, "calc"); err == nil {
		t.Fatal("old assertion should fail after emergency rotate")
	}
	fresh, err := s.Sign([]string{"calc"}, Claims{CallerType: "user", RequestID: "e2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(fresh, jwks, "calc"); err != nil {
		t.Fatal(err)
	}
}

func TestMultiPodRotationAgrees(t *testing.T) {
	ks := &memKeys{}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now, clock := testClock(start)
	a := openTestSigner(t, ks, clock, "unit-test-kek")
	b := openTestSigner(t, ks, clock, "unit-test-kek")
	if a.Kid() != b.Kid() {
		t.Fatalf("pods started with different kids: %s vs %s", a.Kid(), b.Kid())
	}

	*now = start.Add(8*time.Minute + time.Second)
	var wg sync.WaitGroup
	errCh := make(chan error, 2)
	for _, s := range []*Signer{a, b} {
		wg.Add(1)
		go func(s *Signer) {
			defer wg.Done()
			errCh <- s.Tick(context.Background())
		}(s)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := b.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if a.Status().NextKID == "" || a.Status().NextKID != b.Status().NextKID {
		t.Fatalf("pods disagree on next key: %+v vs %+v", a.Status(), b.Status())
	}

	*now = start.Add(10*time.Minute + time.Second)
	wg = sync.WaitGroup{}
	errCh = make(chan error, 2)
	for _, s := range []*Signer{a, b} {
		wg.Add(1)
		go func(s *Signer) {
			defer wg.Done()
			errCh <- s.Tick(context.Background())
		}(s)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := b.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if a.Kid() != b.Kid() {
		t.Fatalf("pods signed with different kids after rotation: %s vs %s", a.Kid(), b.Kid())
	}
	if a.Status().PreviousKID != b.Status().PreviousKID {
		t.Fatalf("pods disagree on previous key: %+v vs %+v", a.Status(), b.Status())
	}
}

func TestEncryptionAtRest(t *testing.T) {
	ks := &memKeys{}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, clock := testClock(start)
	s := openTestSigner(t, ks, clock, "unit-test-kek-value")
	raw, err := s.RawKeyset(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(raw, encPrefix) {
		t.Fatalf("expected encrypted keyset, got %q", raw)
	}
	if strings.Contains(raw, "BEGIN PRIVATE KEY") || strings.Contains(raw, `"private"`) {
		t.Fatal("encrypted keyset leaked private key material")
	}
	login, err := ks.GetMeta(context.Background(), metaLoginStateKey)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(login, encPrefix) {
		t.Fatalf("login state key stored unencrypted: %q", login)
	}

	plainStore := &memKeys{}
	plain := openTestSigner(t, plainStore, clock, "")
	plainRaw, err := plain.RawKeyset(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(plainRaw, encPrefix) {
		t.Fatal("keyset should be plaintext when no KEK is configured")
	}
	if !strings.Contains(plainRaw, "BEGIN PRIVATE KEY") {
		t.Fatal("plaintext keyset should contain the PEM private key")
	}

	reloaded := openTestSigner(t, ks, clock, "unit-test-kek-value")
	if reloaded.Kid() != s.Kid() {
		t.Fatalf("reload kid=%s want %s", reloaded.Kid(), s.Kid())
	}
}

func TestPinnedKeyRejectsEmergencyRotate(t *testing.T) {
	s, err := NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}
	s.pinned = true
	if err := s.EmergencyRotate(context.Background()); err != ErrPinned {
		t.Fatalf("err=%v", err)
	}
}

func TestVerifyUnknownKID(t *testing.T) {
	a, err := NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewSigner("https://gatedock.example")
	if err != nil {
		t.Fatal(err)
	}
	token, err := a.Sign([]string{"calc"}, Claims{CallerType: "user", RequestID: "k1"})
	if err != nil {
		t.Fatal(err)
	}
	jwks, _ := json.Marshal(b.JWKS())
	if _, err := Verify(token, jwks, "calc"); err == nil {
		t.Fatal("expected unknown kid to fail")
	}
}
