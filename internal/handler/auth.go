package handler

import (
	"errors"
	"time"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v3"
	"jobtrack/internal/middleware"
	"jobtrack/internal/model"
	"jobtrack/internal/repository"
	"jobtrack/views/pages"
)

type AuthHandler struct {
	repo      repository.UserRepository
	csrfStore *middleware.CSRFStore
	session   *middleware.SessionStore
}

func NewAuthHandler(repo repository.UserRepository, csrfStore *middleware.CSRFStore, session *middleware.SessionStore) *AuthHandler {
	return &AuthHandler{repo: repo, csrfStore: csrfStore, session: session}
}

func (h *AuthHandler) RegisterRoutes(app *fiber.App) {
	app.Get("/login", h.loginPage)
	app.Post("/login", h.login)
	app.Get("/register", h.registerPage)
	app.Post("/register", h.register)
	app.Post("/logout", h.logout)
}

func (h *AuthHandler) loginPage(c fiber.Ctx) error {
	token := h.csrfStore.Token(middleware.SessionCookieName())
	return render(c, pages.Login(token))
}

func (h *AuthHandler) registerPage(c fiber.Ctx) error {
	token := h.csrfStore.Token(middleware.SessionCookieName())
	return render(c, pages.Register(token))
}

func (h *AuthHandler) login(c fiber.Ctx) error {
	var input model.LoginInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).SendString("input tidak valid")
	}

	user, err := h.repo.FindByEmail(c.Context(), input.Email)
	if err != nil {
		return c.Status(401).SendString(model.ErrInvalidCredentials.Error())
	}
	if err := h.repo.VerifyPassword(user.PasswordHash, input.Password); err != nil {
		return c.Status(401).SendString(model.ErrInvalidCredentials.Error())
	}

	sessionID := h.session.Create(user.ID.String(), 24*time.Hour)
	c.Cookie(&fiber.Cookie{
		Name:     middleware.SessionCookieName(),
		Value:    sessionID,
		Path:     "/",
		HTTPOnly: true,
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   86400,
	})

	return c.Redirect().Status(303).To("/dashboard")
}

func (h *AuthHandler) register(c fiber.Ctx) error {
	var input model.RegisterInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).SendString("input tidak valid")
	}

	if _, err := h.repo.Create(c.Context(), input); err != nil {
		if errors.Is(err, model.ErrEmailExists) {
			return c.Status(409).SendString(err.Error())
		}
		return c.Status(500).SendString("gagal mendaftar")
	}

	return c.Redirect().Status(303).To("/login")
}

func (h *AuthHandler) logout(c fiber.Ctx) error {
	sessionID := c.Cookies(middleware.SessionCookieName())
	if sessionID != "" {
		h.session.Delete(sessionID)
	}
	c.Cookie(&fiber.Cookie{
		Name:     middleware.SessionCookieName(),
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   -1,
	})
	return c.Redirect().Status(303).To("/login")
}

func render(c fiber.Ctx, comp templ.Component) error {
	c.Set("Content-Type", "text/html; charset=utf-8")
	return comp.Render(c.Context(), c.Response().BodyWriter())
}
