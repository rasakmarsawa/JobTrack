package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
	"time"
)

type sessionData struct {
	userID    string
	expiresAt time.Time
}

type SessionStore struct {
	mu   sync.RWMutex
	data map[string]sessionData
}

func NewSessionStore() *SessionStore {
	return &SessionStore{data: make(map[string]sessionData)}
}

func (s *SessionStore) Create(userID string, ttl time.Duration) string {
	b := make([]byte, 32)
	rand.Read(b)
	id := base64.URLEncoding.EncodeToString(b)
	s.mu.Lock()
	s.data[id] = sessionData{userID: userID, expiresAt: time.Now().Add(ttl)}
	s.mu.Unlock()
	return id
}

func (s *SessionStore) Get(id string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.data[id]
	if !ok || time.Now().After(d.expiresAt) {
		return "", false
	}
	return d.userID, true
}

func (s *SessionStore) Delete(id string) {
	s.mu.Lock()
	delete(s.data, id)
	s.mu.Unlock()
}

const sessionCookieName = "jobtrack_session"

func SessionCookieName() string {
	return sessionCookieName
}

func SetSessionCookie(w http.ResponseWriter, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
}

func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
