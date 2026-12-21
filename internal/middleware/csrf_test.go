package middleware

import "testing"

func TestCSRFStore(t *testing.T) {
	store := NewCSRFStore()
	sid := "sess-1"
	if store.Valid(sid, "any") {
		t.Fatal("session baru tidak boleh valid")
	}
	store.SetToken(sid, "tok-123")
	if !store.Valid(sid, "tok-123") {
		t.Fatal("token harus valid")
	}
	if store.Valid(sid, "salah") {
		t.Fatal("token salah tidak boleh valid")
	}
	if store.Valid("", "") {
		t.Fatal("kosong tidak boleh valid")
	}
}
