package store

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/harryosmar/webauthn/models"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
)

// UserStore is an in-memory store for users
type UserStore struct {
	mu    sync.RWMutex
	users map[string]*models.User // key is username
}

// NewUserStore creates a new user store
func NewUserStore() *UserStore {
	return &UserStore{
		users: make(map[string]*models.User),
	}
}

// GetUser retrieves a user by username
func (s *UserStore) GetUser(username string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[username]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// CreateUser creates a new user
func (s *UserStore) CreateUser(username, displayName string) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[username]; exists {
		return nil, ErrUserExists
	}

	// Generate random user ID
	userID := make([]byte, 16)
	if _, err := rand.Read(userID); err != nil {
		return nil, err
	}

	user := &models.User{
		ID:          userID,
		Name:        username,
		DisplayName: displayName,
		Credentials: []webauthn.Credential{},
	}

	s.users[username] = user
	return user, nil
}

// SaveUser updates an existing user
func (s *UserStore) SaveUser(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.users[user.Name] = user
	return nil
}

// ListUsers returns all users (for debugging)
func (s *UserStore) ListUsers() []*models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}

// SessionStore is an in-memory store for WebAuthn sessions
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*webauthn.SessionData // key is session ID
}

// NewSessionStore creates a new session store
func NewSessionStore() *SessionStore {
	return &SessionStore{
		sessions: make(map[string]*webauthn.SessionData),
	}
}

// SaveSession stores a WebAuthn session
func (s *SessionStore) SaveSession(sessionData *webauthn.SessionData) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Generate random session ID
	sessionID := make([]byte, 32)
	if _, err := rand.Read(sessionID); err != nil {
		return "", err
	}

	sessionIDStr := base64.URLEncoding.EncodeToString(sessionID)
	s.sessions[sessionIDStr] = sessionData
	return sessionIDStr, nil
}

// GetSession retrieves a WebAuthn session
func (s *SessionStore) GetSession(sessionID string) (*webauthn.SessionData, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return nil, errors.New("session not found")
	}
	return session, nil
}

// DeleteSession removes a session
func (s *SessionStore) DeleteSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, sessionID)
}
