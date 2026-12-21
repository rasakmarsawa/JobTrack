package middleware

import (
	"testing"
	"time"
)

func TestSessionStore(t *testing.T) {
	store := NewSessionStore()
	id := store.Create("user-1", time.Minute)
	if id == "" {
		t.Fatal("session id tidak boleh kosong")
	}
	userID, ok := store.Get(id)
	if !ok || userID != "user-1" {
		t.Fatal("harus dapat mengembalikan userID")
	}
	store.Delete(id)
	if _, ok := store.Get(id); ok {
		t.Fatal("setelah dihapus session tidak boleh ditemukan")
	}
}
