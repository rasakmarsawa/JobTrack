package repository

import (
	"context"
	"testing"

	"jobtrack/internal/model"
	"golang.org/x/crypto/bcrypt"
)

func TestHashingRoundTrip(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("rahasia123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("rahasia123")); err != nil {
		t.Fatal("password cocok harus valid")
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("salah")); err == nil {
		t.Fatal("password salah harus ditolak")
	}
}

type mockUserRepo struct {
	users      map[string]*model.User
	createErr  error
	findErr    error
	verifyErr  error
	verifyPass bool
}

func (m *mockUserRepo) Create(ctx context.Context, input model.RegisterInput) (*model.User, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	if _, ok := m.users[input.Email]; ok {
		return nil, model.ErrEmailExists
	}
	u := &model.User{Email: input.Email, Name: input.Name}
	m.users[input.Email] = u
	return u, nil
}

func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	u, ok := m.users[email]
	if !ok {
		return nil, model.ErrInvalidCredentials
	}
	return u, nil
}

func (m *mockUserRepo) VerifyPassword(hash, password string) error {
	if m.verifyErr != nil {
		return m.verifyErr
	}
	if !m.verifyPass {
		return model.ErrInvalidCredentials
	}
	return nil
}

func TestRepoCreateEmailExists(t *testing.T) {
	repo := &mockUserRepo{users: map[string]*model.User{"a@b.c": {Email: "a@b.c"}}}
	if _, err := repo.Create(context.Background(), model.RegisterInput{Email: "a@b.c"}); err != model.ErrEmailExists {
		t.Fatalf("hanya ErrEmailExists, dapat %v", err)
	}
}
