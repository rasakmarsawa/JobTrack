package database

import (
	"context"
	"testing"
)

func TestNewPoolPingsDatabase(t *testing.T) {
	if pool, err := New(context.Background(), ""); err == nil {
		pool.Close()
		t.Fatal("harus gagal karena connection string kosong")
	}
}
