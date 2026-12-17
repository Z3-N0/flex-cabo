// Package session keeps logged-in sessions in memory. A session exists only
// for a logged-in user: it is created at login, never before, so a session ID
// can't be planted on a user ahead of time (session fixation).
package session

import (
	"context"
	"crypto/rand"
	"sync"
	"time"
)

// cleanupInterval is how often Run deletes expired sessions.
const cleanupInterval = 10 * time.Minute

// Session is one logged-in browser.
type Session struct {
	ID        string
	UserID    int64
	UserName  string // shown in the header without a DB query per request
	ExpiresAt time.Time
}

// Manager stores sessions in memory. A restart logs everyone out.
//
// Sessions are stored and returned as values, so callers get a copy and
// can't change shared state without going through the Manager.
type Manager struct {
	mu       sync.Mutex // not RWMutex: every Get writes (sliding expiry)
	sessions map[string]Session
	ttl      time.Duration
}

// NewManager returns a Manager whose sessions expire after ttl without use.
func NewManager(ttl time.Duration) *Manager {
	return &Manager{sessions: make(map[string]Session), ttl: ttl}
}

// Create starts a new session for a user with a fresh random ID.
func (m *Manager) Create(userID int64, userName string) Session {
	s := Session{
		ID:        rand.Text(), // 26 chars, ~130 bits from crypto/rand
		UserID:    userID,
		UserName:  userName,
		ExpiresAt: time.Now().Add(m.ttl),
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.ID] = s
	return s
}

// Get returns the session with this ID and extends its expiry (sliding TTL).
// An expired session is deleted and reported as missing.
func (m *Manager) Get(id string) (Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.sessions[id]
	if !ok {
		return Session{}, false
	}
	now := time.Now()
	if !now.Before(s.ExpiresAt) {
		delete(m.sessions, id)
		return Session{}, false
	}
	s.ExpiresAt = now.Add(m.ttl)
	m.sessions[id] = s
	return s, true
}

// Destroy deletes the session (logout). Unknown IDs are ignored.
func (m *Manager) Destroy(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, id)
}

// Run deletes expired sessions every few minutes until ctx is cancelled.
// Without it, sessions that are never used again would stay in memory forever.
func (m *Manager) Run(ctx context.Context) {
	t := time.NewTicker(cleanupInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.deleteExpired()
		}
	}
}

func (m *Manager) deleteExpired() {
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, s := range m.sessions {
		if !now.Before(s.ExpiresAt) {
			delete(m.sessions, id)
		}
	}
}
