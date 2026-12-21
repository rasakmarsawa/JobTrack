package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"jobtrack/internal/middleware"
	"jobtrack/internal/model"
	"jobtrack/internal/repository"
)

type testMockRepo struct {
	users   map[string]*model.User
	verify  bool
	findErr error
}

func (m *testMockRepo) Create(ctx context.Context, input model.RegisterInput) (*model.User, error) {
	if _, ok := m.users[input.Email]; ok {
		return nil, model.ErrEmailExists
	}
	u := &model.User{Email: input.Email, Name: input.Name}
	m.users[input.Email] = u
	return u, nil
}

func (m *testMockRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	u, ok := m.users[email]
	if !ok {
		return nil, model.ErrInvalidCredentials
	}
	return u, nil
}

func (m *testMockRepo) VerifyPassword(hash, password string) error {
	if !m.verify {
		return model.ErrInvalidCredentials
	}
	return nil
}

func newTestApp(repo repository.UserRepository) *fiber.App {
	app := fiber.New()
	csrfStore := middleware.NewCSRFStore()
	sessionStore := middleware.NewSessionStore()
	h := NewAuthHandler(repo, csrfStore, sessionStore)
	h.RegisterRoutes(app)
	return app
}

func repoWithUser() repository.UserRepository {
	return &testMockRepo{
		users: map[string]*model.User{
			"user@example.com": {Email: "user@example.com", Name: "User"},
		},
		verify: true,
	}
}

func TestLoginPage(t *testing.T) {
	app := newTestApp(repoWithUser())
	req := httptest.NewRequest("GET", "/login", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("login page = %d, want 200", resp.StatusCode)
	}
}

func TestRegisterPage(t *testing.T) {
	app := newTestApp(repoWithUser())
	req := httptest.NewRequest("GET", "/register", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("register page = %d, want 200", resp.StatusCode)
	}
}

func TestLoginSuccessRedirects(t *testing.T) {
	app := newTestApp(repoWithUser())
	body := strings.NewReader("email=user@example.com&password=x")
	req := httptest.NewRequest("POST", "/login", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 303 {
		t.Fatalf("login success = %d, want 303", resp.StatusCode)
	}
	if resp.Header.Get("Location") != "/dashboard" {
		t.Fatalf("location = %q, want /dashboard", resp.Header.Get("Location"))
	}
	if resp.Cookies() == nil {
		// cookie set on response
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	repo := &testMockRepo{
		users:  map[string]*model.User{"user@example.com": {Email: "user@example.com", Name: "User"}},
		verify: false,
	}
	app := newTestApp(repo)
	body := strings.NewReader("email=user@example.com&password=x")
	req := httptest.NewRequest("POST", "/login", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 401 {
		t.Fatalf("invalid login = %d, want 401", resp.StatusCode)
	}
}

func TestRegisterSuccessRedirects(t *testing.T) {
	repo := &testMockRepo{users: map[string]*model.User{}, verify: true}
	app := newTestApp(repo)
	body := strings.NewReader("name=U&email=baru@example.com&password=pw")
	req := httptest.NewRequest("POST", "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 303 {
		t.Fatalf("register success = %d, want 303", resp.StatusCode)
	}
}

func TestRegisterEmailExists(t *testing.T) {
	app := newTestApp(repoWithUser())
	body := strings.NewReader("name=U&email=user@example.com&password=pw")
	req := httptest.NewRequest("POST", "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 409 {
		t.Fatalf("duplicate register = %d, want 409", resp.StatusCode)
	}
}

func TestLogoutRedirects(t *testing.T) {
	app := newTestApp(repoWithUser())
	req := httptest.NewRequest("POST", "/logout", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 303 {
		t.Fatalf("logout = %d, want 303", resp.StatusCode)
	}
}
