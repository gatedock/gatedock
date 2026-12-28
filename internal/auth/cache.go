package auth

import (
	"sync"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

type cachedSession struct {
	sess    store.Session
	user    store.User
	expires time.Time
}

type cachedToken struct {
	tok     store.APIToken
	expires time.Time
}

// AuthCache is a short-TTL in-memory cache for sessions and API tokens.
type AuthCache struct {
	mu       sync.Mutex
	ttl      time.Duration
	sessions map[string]cachedSession
	tokens   map[string]cachedToken
	touch    map[string]time.Time
}

// NewAuthCache builds a cache with the given TTL (default 20s).
func NewAuthCache(ttl time.Duration) *AuthCache {
	if ttl <= 0 {
		ttl = 20 * time.Second
	}
	return &AuthCache{
		ttl:      ttl,
		sessions: map[string]cachedSession{},
		tokens:   map[string]cachedToken{},
		touch:    map[string]time.Time{},
	}
}

func (c *AuthCache) getSession(id string) (cachedSession, bool) {
	if c == nil {
		return cachedSession{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	ent, ok := c.sessions[id]
	if !ok || time.Now().After(ent.expires) {
		return cachedSession{}, false
	}
	return ent, true
}

func (c *AuthCache) putSession(sess store.Session, user store.User) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sessions[sess.ID] = cachedSession{sess: sess, user: user, expires: time.Now().Add(c.ttl)}
}

func (c *AuthCache) dropSession(id string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.sessions, id)
}

func (c *AuthCache) dropUserSessions(userID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, ent := range c.sessions {
		if ent.user.ID == userID {
			delete(c.sessions, id)
		}
	}
}

func (c *AuthCache) getToken(hash string) (cachedToken, bool) {
	if c == nil {
		return cachedToken{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	ent, ok := c.tokens[hash]
	if !ok || time.Now().After(ent.expires) {
		return cachedToken{}, false
	}
	return ent, true
}

func (c *AuthCache) putToken(hash string, tok store.APIToken) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tokens[hash] = cachedToken{tok: tok, expires: time.Now().Add(c.ttl)}
}

func (c *AuthCache) dropTokenHash(hash string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.tokens, hash)
}

func (c *AuthCache) dropTokenID(id string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for hash, ent := range c.tokens {
		if ent.tok.ID == id {
			delete(c.tokens, hash)
		}
	}
}

func (c *AuthCache) dropPrincipalTokens(principalID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for hash, ent := range c.tokens {
		if ent.tok.PrincipalID == principalID || ent.tok.OwnerID == principalID {
			delete(c.tokens, hash)
		}
	}
}

func (c *AuthCache) shouldTouch(id string, every time.Duration) bool {
	if c == nil {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	last, ok := c.touch[id]
	now := time.Now()
	if ok && now.Sub(last) < every {
		return false
	}
	c.touch[id] = now
	return true
}
