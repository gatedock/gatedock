package assertion

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	DefaultRotateEvery = 90 * 24 * time.Hour
	DefaultPrepublish  = 24 * time.Hour
	DefaultGrace       = 5 * time.Minute
	encPrefix          = "enc:v1:"
	casAttempts        = 8
)

// ErrPinned is returned when emergency rotation is requested for an operator-managed key.
var ErrPinned = errors.New("assertion key is pinned by operator configuration; automatic rotation is disabled")

// Options configures how the Gateway loads and rotates assertion keys.
type Options struct {
	Issuer      string
	KeyMaterial string
	KeyFile     string
	KEKMaterial string
	KEKFile     string
	Store       KeyStore
	RotateEvery time.Duration
	Prepublish  time.Duration
	Grace       time.Duration
	Poll        time.Duration
	Now         func() time.Time
	Logf        func(string, ...any)
	OnEvent     func(action, note string, detail any)
}

// Status is the public rotation state published to administrators.
type Status struct {
	Pinned         bool      `json:"pinned"`
	Rotation       bool      `json:"rotation_enabled"`
	CurrentKID     string    `json:"current_kid"`
	NextKID        string    `json:"next_kid,omitempty"`
	PreviousKID    string    `json:"previous_kid,omitempty"`
	RotatedAt      time.Time `json:"rotated_at,omitempty"`
	NextRotationAt time.Time `json:"next_rotation_at,omitempty"`
	RotateEvery    string    `json:"rotate_every,omitempty"`
	Prepublish     string    `json:"prepublish,omitempty"`
	Grace          string    `json:"grace,omitempty"`
}

type storedKey struct {
	KID       string    `json:"kid"`
	Private   string    `json:"private"`
	CreatedAt time.Time `json:"created_at"`
}

type storedKeyset struct {
	Version          int64      `json:"version"`
	Current          storedKey  `json:"current"`
	Next             *storedKey `json:"next,omitempty"`
	Previous         *storedKey `json:"previous,omitempty"`
	RotatedAt        time.Time  `json:"rotated_at"`
	PreviousRetireAt *time.Time `json:"previous_retire_at,omitempty"`
}

// Rotator coordinates scheduled and emergency assertion-key rotation.
type Rotator struct {
	store       KeyStore
	kek         []byte
	rotateEvery time.Duration
	prepublish  time.Duration
	grace       time.Duration
	poll        time.Duration
	now         func() time.Time
	logf        func(string, ...any)
	onEvent     func(action, note string, detail any)
	signer      *Signer

	mu      sync.Mutex
	raw     string
	version int64
}

// Open loads or creates the Gateway assertion signer.
func Open(ctx context.Context, opts Options) (*Signer, error) {
	if opts.Now == nil {
		opts.Now = func() time.Time { return time.Now().UTC() }
	}
	if opts.Logf == nil {
		opts.Logf = log.Printf
	}
	if opts.RotateEvery <= 0 {
		opts.RotateEvery = DefaultRotateEvery
	}
	if opts.Prepublish <= 0 {
		opts.Prepublish = DefaultPrepublish
	}
	if opts.Grace <= 0 {
		opts.Grace = DefaultGrace
	}
	if opts.Poll <= 0 {
		opts.Poll = 3 * time.Second
	}

	rawKey, err := readSecret(opts.KeyMaterial, opts.KeyFile, "assertion_key_file")
	if err != nil {
		return nil, err
	}
	if rawKey != "" {
		priv, err := ParsePrivateKey(rawKey)
		if err != nil {
			return nil, err
		}
		s, err := NewSignerFromKey(opts.Issuer, priv)
		if err != nil {
			return nil, err
		}
		s.pinned = true
		opts.Logf("assertion key is pinned by operator configuration; automatic rotation is disabled")
		return s, nil
	}

	kekRaw, err := readSecret(opts.KEKMaterial, opts.KEKFile, "key_encryption_key_file")
	if err != nil {
		return nil, err
	}
	var kek []byte
	if kekRaw != "" {
		kek, err = ParseKEK(kekRaw)
		if err != nil {
			return nil, err
		}
	} else if opts.Store != nil {
		opts.Logf("warning: assertion keys are stored unencrypted in the database; set GATEDOCK_KEY_ENCRYPTION_KEY or GATEDOCK_KEY_ENCRYPTION_KEY_FILE so a database dump cannot forge assertions")
	}

	if opts.Store == nil {
		return NewSigner(opts.Issuer)
	}

	s, err := NewSigner(opts.Issuer)
	if err != nil {
		return nil, err
	}
	r := &Rotator{
		store:       opts.Store,
		kek:         kek,
		rotateEvery: opts.RotateEvery,
		prepublish:  opts.Prepublish,
		grace:       opts.Grace,
		poll:        opts.Poll,
		now:         opts.Now,
		logf:        opts.Logf,
		onEvent:     opts.OnEvent,
		signer:      s,
	}
	s.rotator = r
	if err := r.loadLoginStateKey(ctx); err != nil {
		return nil, err
	}
	if err := r.Tick(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func readSecret(material, file, fileLabel string) (string, error) {
	raw := strings.TrimSpace(material)
	if raw == "" && strings.TrimSpace(file) != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("%s: %w", fileLabel, err)
		}
		raw = strings.TrimSpace(string(data))
	}
	return raw, nil
}

// ParseKEK accepts a 32-byte key as raw bytes, standard/raw base64, or hex.
// Any other non-empty string is hashed with SHA-256 so operators can supply a passphrase.
func ParseKEK(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty key-encryption key")
	}
	if decoded, err := hex.DecodeString(raw); err == nil && len(decoded) == 32 {
		return decoded, nil
	}
	if decoded, err := base64.StdEncoding.DecodeString(raw); err == nil && len(decoded) == 32 {
		return decoded, nil
	}
	if decoded, err := base64.RawURLEncoding.DecodeString(raw); err == nil && len(decoded) == 32 {
		return decoded, nil
	}
	if len(raw) == 32 {
		return []byte(raw), nil
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:], nil
}

func seal(kek, plain []byte) (string, error) {
	if len(kek) == 0 {
		return string(plain), nil
	}
	block, err := aes.NewCipher(kek)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, plain, []byte("gatedock.assertion.v1"))
	return encPrefix + base64.StdEncoding.EncodeToString(out), nil
}

func openSealed(kek []byte, raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, encPrefix) {
		return []byte(raw), nil
	}
	if len(kek) == 0 {
		return nil, fmt.Errorf("assertion keys are encrypted; set GATEDOCK_KEY_ENCRYPTION_KEY or GATEDOCK_KEY_ENCRYPTION_KEY_FILE")
	}
	blob, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(raw, encPrefix))
	if err != nil {
		return nil, fmt.Errorf("assertion key ciphertext: %w", err)
	}
	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(blob) < gcm.NonceSize() {
		return nil, fmt.Errorf("assertion key ciphertext is truncated")
	}
	plain, err := gcm.Open(nil, blob[:gcm.NonceSize()], blob[gcm.NonceSize():], []byte("gatedock.assertion.v1"))
	if err != nil {
		return nil, fmt.Errorf("decrypt assertion keys: %w", err)
	}
	return plain, nil
}

func generateStoredKey(now time.Time) (storedKey, publishedKey, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return storedKey{}, publishedKey{}, err
	}
	encoded, err := EncodePrivateKey(priv)
	if err != nil {
		return storedKey{}, publishedKey{}, err
	}
	pub, err := keyFromPrivate(priv)
	if err != nil {
		return storedKey{}, publishedKey{}, err
	}
	return storedKey{KID: pub.kid, Private: encoded, CreatedAt: now}, pub, nil
}

func publishedFromStored(k storedKey) (publishedKey, error) {
	priv, err := ParsePrivateKey(k.Private)
	if err != nil {
		return publishedKey{}, err
	}
	pub, err := keyFromPrivate(priv)
	if err != nil {
		return publishedKey{}, err
	}
	if k.KID != "" && k.KID != pub.kid {
		return publishedKey{}, fmt.Errorf("stored kid %q does not match key", k.KID)
	}
	return pub, nil
}

func (r *Rotator) loadLoginStateKey(ctx context.Context) error {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return err
	}
	encoded := base64.StdEncoding.EncodeToString(secret[:])
	sealed, err := seal(r.kek, []byte(encoded))
	if err != nil {
		return err
	}
	stored, err := r.store.EnsureMeta(ctx, metaLoginStateKey, sealed)
	if err != nil {
		return err
	}
	plain, err := openSealed(r.kek, stored)
	if err != nil {
		return err
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(plain)))
	if err != nil || len(decoded) != 32 {
		// Accept a previously stored raw value hashed to 32 bytes.
		sum := sha256.Sum256(plain)
		decoded = sum[:]
	}
	r.signer.mu.Lock()
	r.signer.loginStateKey = decoded
	r.signer.mu.Unlock()
	if len(r.kek) > 0 && !strings.HasPrefix(strings.TrimSpace(stored), encPrefix) {
		resealed, err := seal(r.kek, plain)
		if err == nil {
			_, _ = r.store.CompareAndSwapMeta(ctx, metaLoginStateKey, stored, resealed)
		}
	}
	return nil
}

func (r *Rotator) encodeKeyset(ks storedKeyset) (string, error) {
	plain, err := json.Marshal(ks)
	if err != nil {
		return "", err
	}
	return seal(r.kek, plain)
}

func (r *Rotator) decodeKeyset(raw string) (storedKeyset, error) {
	plain, err := openSealed(r.kek, raw)
	if err != nil {
		return storedKeyset{}, err
	}
	var ks storedKeyset
	if err := json.Unmarshal(plain, &ks); err != nil {
		return storedKeyset{}, fmt.Errorf("assertion keyset: %w", err)
	}
	if ks.Current.Private == "" {
		return storedKeyset{}, fmt.Errorf("assertion keyset is missing the current key")
	}
	return ks, nil
}

func (r *Rotator) apply(ks storedKeyset) error {
	current, err := publishedFromStored(ks.Current)
	if err != nil {
		return err
	}
	var next, previous *publishedKey
	if ks.Next != nil {
		k, err := publishedFromStored(*ks.Next)
		if err != nil {
			return err
		}
		next = &k
	}
	if ks.Previous != nil {
		k, err := publishedFromStored(*ks.Previous)
		if err != nil {
			return err
		}
		previous = &k
	}
	r.signer.mu.Lock()
	r.signer.current = current
	r.signer.next = next
	r.signer.previous = previous
	r.signer.mu.Unlock()
	r.version = ks.Version
	return nil
}

func (r *Rotator) loadRaw(ctx context.Context) (string, storedKeyset, error) {
	raw, err := r.store.GetMeta(ctx, metaAssertionSet)
	if err != nil || strings.TrimSpace(raw) == "" {
		now := r.now()
		current, _, genErr := generateStoredKey(now)
		if genErr != nil {
			return "", storedKeyset{}, genErr
		}
		initial := storedKeyset{Version: 1, Current: current, RotatedAt: now}
		encoded, encErr := r.encodeKeyset(initial)
		if encErr != nil {
			return "", storedKeyset{}, encErr
		}
		stored, ensErr := r.store.EnsureMeta(ctx, metaAssertionSet, encoded)
		if ensErr != nil {
			return "", storedKeyset{}, ensErr
		}
		ks, decErr := r.decodeKeyset(stored)
		return stored, ks, decErr
	}
	ks, decErr := r.decodeKeyset(raw)
	return raw, ks, decErr
}

func (r *Rotator) persist(ctx context.Context, oldRaw string, ks storedKeyset) (string, storedKeyset, bool, error) {
	ks.Version++
	encoded, err := r.encodeKeyset(ks)
	if err != nil {
		return "", storedKeyset{}, false, err
	}
	ok, err := r.store.CompareAndSwapMeta(ctx, metaAssertionSet, oldRaw, encoded)
	if err != nil {
		return "", storedKeyset{}, false, err
	}
	if !ok {
		return "", storedKeyset{}, false, nil
	}
	return encoded, ks, true, nil
}

func cloneKey(k *storedKey) *storedKey {
	if k == nil {
		return nil
	}
	cp := *k
	return &cp
}

func (r *Rotator) plan(ks storedKeyset, now time.Time) (storedKeyset, []rotationEvent, bool, error) {
	next := ks
	next.Next = cloneKey(ks.Next)
	next.Previous = cloneKey(ks.Previous)
	if ks.PreviousRetireAt != nil {
		t := *ks.PreviousRetireAt
		next.PreviousRetireAt = &t
	}
	var events []rotationEvent
	changed := false

	rotateAt := ks.RotatedAt.Add(r.rotateEvery)
	prepublishAt := rotateAt.Add(-r.prepublish)

	if next.Previous != nil && next.PreviousRetireAt != nil && !now.Before(*next.PreviousRetireAt) {
		retired := next.Previous.KID
		next.Previous = nil
		next.PreviousRetireAt = nil
		changed = true
		events = append(events, rotationEvent{
			action: "assertion.retire",
			note:   "retired previous Gateway assertion signing key " + retired,
			detail: map[string]any{"kid": retired, "reason": "grace"},
		})
	}

	if !now.Before(rotateAt) {
		if next.Next == nil {
			generated, _, err := generateStoredKey(now)
			if err != nil {
				return storedKeyset{}, nil, false, err
			}
			next.Next = &generated
		}
		prev := next.Current
		next.Previous = &prev
		next.Current = *next.Next
		next.Next = nil
		next.RotatedAt = now
		retireAt := now.Add(r.grace)
		next.PreviousRetireAt = &retireAt
		changed = true
		events = append(events, rotationEvent{
			action: "assertion.rotate",
			note:   "rotated Gateway assertion signing key on schedule to " + next.Current.KID,
			detail: map[string]any{
				"reason":       "scheduled",
				"current_kid":  next.Current.KID,
				"previous_kid": prev.KID,
			},
		})
		return next, events, changed, nil
	}

	if next.Next == nil && !now.Before(prepublishAt) {
		generated, _, err := generateStoredKey(now)
		if err != nil {
			return storedKeyset{}, nil, false, err
		}
		next.Next = &generated
		changed = true
		events = append(events, rotationEvent{
			action: "assertion.prepublish",
			note:   "pre-published next Gateway assertion signing key " + generated.KID,
			detail: map[string]any{"kid": generated.KID, "reason": "scheduled"},
		})
	}
	return next, events, changed, nil
}

type rotationEvent struct {
	action string
	note   string
	detail any
}

func (r *Rotator) emit(events []rotationEvent) {
	if r.onEvent == nil {
		return
	}
	for _, ev := range events {
		r.onEvent(ev.action, ev.note, ev.detail)
	}
}

// Tick reloads the shared key set, performs any due rotation, and updates the signer.
func (r *Rotator) Tick(ctx context.Context) error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i < casAttempts; i++ {
		raw, ks, err := r.loadRaw(ctx)
		if err != nil {
			return err
		}
		planned, events, changed, err := r.plan(ks, r.now())
		if err != nil {
			return err
		}
		if !changed {
			if len(r.kek) > 0 && !strings.HasPrefix(strings.TrimSpace(raw), encPrefix) {
				encoded, encErr := r.encodeKeyset(ks)
				if encErr != nil {
					return encErr
				}
				ok, casErr := r.store.CompareAndSwapMeta(ctx, metaAssertionSet, raw, encoded)
				if casErr != nil {
					return casErr
				}
				if !ok {
					continue
				}
				raw = encoded
			}
			r.raw = raw
			return r.apply(ks)
		}
		newRaw, stored, ok, err := r.persist(ctx, raw, planned)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		r.raw = newRaw
		if err := r.apply(stored); err != nil {
			return err
		}
		r.emit(events)
		return nil
	}
	return fmt.Errorf("assertion key rotation conflicted with another Gateway replica")
}

// EmergencyRotate generates a new current key and drops every previous key immediately.
func (r *Rotator) EmergencyRotate(ctx context.Context) error {
	if r == nil {
		return ErrPinned
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i < casAttempts; i++ {
		raw, ks, err := r.loadRaw(ctx)
		if err != nil {
			return err
		}
		now := r.now()
		generated, _, err := generateStoredKey(now)
		if err != nil {
			return err
		}
		ks.Current = generated
		ks.Next = nil
		ks.Previous = nil
		ks.PreviousRetireAt = nil
		ks.RotatedAt = now
		newRaw, stored, ok, err := r.persist(ctx, raw, ks)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		r.raw = newRaw
		if err := r.apply(stored); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("assertion key rotation conflicted with another Gateway replica")
}

// Status returns the administrator-facing rotation state.
func (s *Signer) Status() Status {
	s.mu.RLock()
	st := Status{
		Pinned:     s.pinned,
		Rotation:   s.rotator != nil && !s.pinned,
		CurrentKID: s.current.kid,
	}
	if s.next != nil {
		st.NextKID = s.next.kid
	}
	if s.previous != nil {
		st.PreviousKID = s.previous.kid
	}
	r := s.rotator
	s.mu.RUnlock()
	if r != nil {
		st.RotateEvery = r.rotateEvery.String()
		st.Prepublish = r.prepublish.String()
		st.Grace = r.grace.String()
		r.mu.Lock()
		raw := r.raw
		r.mu.Unlock()
		if raw != "" {
			if ks, err := r.decodeKeyset(raw); err == nil {
				st.RotatedAt = ks.RotatedAt
				st.NextRotationAt = ks.RotatedAt.Add(r.rotateEvery)
			}
		}
	}
	return st
}

// Tick reloads keys from the store and applies any due rotation.
func (s *Signer) Tick(ctx context.Context) error {
	if s == nil || s.rotator == nil {
		return nil
	}
	return s.rotator.Tick(ctx)
}

// EmergencyRotate rotates immediately and drops the old key.
func (s *Signer) EmergencyRotate(ctx context.Context) error {
	if s == nil {
		return ErrPinned
	}
	if s.Pinned() || s.rotator == nil {
		return ErrPinned
	}
	return s.rotator.EmergencyRotate(ctx)
}

// SetEventHandler registers a callback for rotation audit events.
func (s *Signer) SetEventHandler(fn func(action, note string, detail any)) {
	if s == nil || s.rotator == nil {
		return
	}
	s.rotator.mu.Lock()
	s.rotator.onEvent = fn
	s.rotator.mu.Unlock()
}

// SetClock overrides the rotator clock. Tests use this to advance rotation windows.
func (s *Signer) SetClock(now func() time.Time) {
	if s == nil || s.rotator == nil || now == nil {
		return
	}
	s.rotator.mu.Lock()
	s.rotator.now = now
	s.rotator.mu.Unlock()
}

// StartPoller reloads the shared key set on the existing Gateway polling interval.
func (s *Signer) StartPoller(ctx context.Context) {
	if s == nil || s.rotator == nil {
		return
	}
	interval := s.rotator.poll
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := s.Tick(context.Background()); err != nil {
					s.rotator.logf("assertion key poll: %v", err)
				}
			}
		}
	}()
}

// RawKeyset returns the stored keyset blob. Tests use it to assert encryption at rest.
func (s *Signer) RawKeyset(ctx context.Context) (string, error) {
	if s == nil || s.rotator == nil {
		return "", fmt.Errorf("no stored assertion keyset")
	}
	return s.rotator.store.GetMeta(ctx, metaAssertionSet)
}
