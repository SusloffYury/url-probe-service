// Package auth provides authentication logic and credential management
// for the URL probing service.
// It handles user credential storage and simple token generation
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

type Manager struct {
	tokens map[string]time.Time
	mu     sync.RWMutex
	ttl    time.Duration
}

func New(ttl time.Duration) *Manager {
	m := &Manager{
		tokens: make(map[string]time.Time),
		ttl:    ttl,
	}
	go m.cleanup()
	return m
}

func (m *Manager) Generate() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)

	m.mu.Lock()
	m.tokens[token] = time.Now().Add(m.ttl)
	m.mu.Unlock()

	return token
}

func (m *Manager) Validate(token string) bool {
	m.mu.RLock()
	expiry, ok := m.tokens[token]
	m.mu.RUnlock()

	if !ok || time.Now().After(expiry) {
		return false
	}
	return true
}
func (m *Manager) cleanup() {
	for {
		time.Sleep(10 * time.Second)
		m.mu.Lock()
		for t, exp := range m.tokens {
			if time.Now().After(exp) {
				delete(m.tokens, t)
			}
		}
		m.mu.Unlock()
	}
}
