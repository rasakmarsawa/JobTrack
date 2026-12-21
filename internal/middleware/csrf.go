package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
)

type CSRFStore struct {
	mu   sync.RWMutex
	tokens map[string]string // sessionID -> token
}

func NewCSRFStore() *CSRFStore {
	return &CSRFStore{tokens: make(map[string]string)}
}

func (s *CSRFStore) Token(sessionID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tokens[sessionID]
}

func (s *CSRFStore) SetToken(sessionID, token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[sessionID] = token
}

func (s *CSRFStore) Valid(sessionID, token string) bool {
	if sessionID == "" || token == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tokens[sessionID] == token
}

func generateCSRFToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func CSRFMiddleware(store *CSRFStore, sessionCookieName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			cookie, err := r.Cookie(sessionCookieName)
			if err != nil {
				http.Error(w, "CSRF: session tidak ditemukan", http.StatusForbidden)
				return
			}

			token := r.Header.Get("X-CSRF-Token")
			if !store.Valid(cookie.Value, token) {
				http.Error(w, "CSRF token tidak valid", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
