package repository

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrSessionNotFound = errors.New("refresh session not found or already rotated")
	ErrSessionExpired  = errors.New("refresh session has expired")
)

// RefreshSession menyimpan metadata sesi Refresh Token aktif (setara key Redis `session:{sid}`).
type RefreshSession struct {
	SessionID string    `json:"session_id"`
	UserID    string    `json:"user_id"`
	TenantID  string    `json:"tenant_id"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// SessionStore mendefinisikan kontrak penyimpanan sesi Refresh Token dan blacklist Access Token (Redis).
type SessionStore interface {
	SaveRefreshSession(ctx context.Context, session RefreshSession) error
	GetRefreshSession(ctx context.Context, sessionID string) (*RefreshSession, error)
	DeleteRefreshSession(ctx context.Context, sessionID string) error
	BlacklistAccessToken(ctx context.Context, jti string, expiresAt time.Time) error
	IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}

// MemorySessionStore adalah implementasi thread-safe dari SessionStore dengan dukungan TTL otomatis.
type MemorySessionStore struct {
	mu        sync.RWMutex
	sessions  map[string]RefreshSession
	blacklist map[string]time.Time
}

// NewMemorySessionStore membuat instance MemorySessionStore.
func NewMemorySessionStore() *MemorySessionStore {
	return &MemorySessionStore{
		sessions:  make(map[string]RefreshSession),
		blacklist: make(map[string]time.Time),
	}
}

func (s *MemorySessionStore) SaveRefreshSession(_ context.Context, session RefreshSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.SessionID] = session
	return nil
}

func (s *MemorySessionStore) GetRefreshSession(_ context.Context, sessionID string) (*RefreshSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sess, exists := s.sessions[sessionID]
	if !exists {
		return nil, ErrSessionNotFound
	}
	if time.Now().UTC().After(sess.ExpiresAt) {
		return nil, ErrSessionExpired
	}
	return &sess, nil
}

func (s *MemorySessionStore) DeleteRefreshSession(_ context.Context, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
	return nil
}

func (s *MemorySessionStore) BlacklistAccessToken(_ context.Context, jti string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blacklist[jti] = expiresAt
	return nil
}

func (s *MemorySessionStore) IsAccessTokenBlacklisted(_ context.Context, jti string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	exp, exists := s.blacklist[jti]
	if !exists {
		return false, nil
	}
	if time.Now().UTC().After(exp) {
		return false, nil
	}
	return true, nil
}
