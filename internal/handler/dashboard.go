package handler

import (
	"github.com/gofiber/fiber/v3"
	"jobtrack/internal/middleware"
	"jobtrack/internal/repository"
	"jobtrack/views/pages"
)

type DashboardHandler struct {
	repo        repository.DashboardRepository
	sessionStore *middleware.SessionStore
}

func NewDashboardHandler(repo repository.DashboardRepository, sessionStore *middleware.SessionStore) *DashboardHandler {
	return &DashboardHandler{repo: repo, sessionStore: sessionStore}
}

func (h *DashboardHandler) RegisterRoutes(app *fiber.App) {
	app.Get("/", h.Dashboard)
	app.Get("/dashboard", h.Dashboard)
	app.Get("/api/dashboard/charts", h.charts)
}

func (h *DashboardHandler) charts(c fiber.Ctx) error {
	sessionID := c.Cookies(middleware.SessionCookieName())
	if sessionID == "" {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}
	userID, ok := h.sessionStore.Get(sessionID)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}

	statusChart, err := h.repo.GetStatusChart(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	monthlyTrend, err := h.repo.GetMonthlyTrend(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"statusChart": statusChart, "monthlyTrend": monthlyTrend})
}

func (h *DashboardHandler) Dashboard(c fiber.Ctx) error {
	sessionID := c.Cookies(middleware.SessionCookieName())
	if sessionID == "" {
		return c.Redirect().Status(303).To("/login")
	}
	userID, ok := h.sessionStore.Get(sessionID)
	if !ok {
		return c.Redirect().Status(303).To("/login")
	}

	kpi, err := h.repo.GetKPI(c.Context(), userID)
	if err != nil {
		return c.Status(500).SendString("gagal memuat KPI")
	}

	c.Set("Content-Type", "text/html; charset=utf-8")
	return pages.Dashboard(kpi).Render(c.Context(), c.Response().BodyWriter())
}
