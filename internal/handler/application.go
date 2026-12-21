package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"jobtrack/internal/middleware"
	"jobtrack/internal/model"
	"jobtrack/internal/repository"
	"jobtrack/views/pages"
	"jobtrack/views/partials"
)

type ApplicationHandler struct {
	repo         repository.ApplicationRepository
	logs         repository.LogsRepository
	sessionStore *middleware.SessionStore
	csrfStore    *middleware.CSRFStore
}

func NewApplicationHandler(repo repository.ApplicationRepository, logs repository.LogsRepository, sessionStore *middleware.SessionStore, csrfStore *middleware.CSRFStore) *ApplicationHandler {
	return &ApplicationHandler{repo: repo, logs: logs, sessionStore: sessionStore, csrfStore: csrfStore}
}

func (h *ApplicationHandler) csrfToken(c fiber.Ctx) string {
	return h.csrfStore.Token(middleware.SessionCookieName())
}

func (h *ApplicationHandler) RegisterRoutes(app *fiber.App) {
	app.Get("/applications", h.listPage)
	app.Get("/api/applications", h.listDataTables)
	app.Get("/applications/new", h.newForm)
	app.Post("/applications", h.create)
	app.Get("/applications/:id", h.detail)
	app.Get("/applications/:id/edit", h.editForm)
	app.Put("/applications/:id", h.update)
	app.Patch("/applications/:id/status", h.updateStatus)
	app.Delete("/applications/:id", h.delete)
	app.Post("/applications/:id/logs", h.addLog)
}

func (h *ApplicationHandler) userID(c fiber.Ctx) (uuid.UUID, bool) {
	sessionID := c.Cookies(middleware.SessionCookieName())
	if sessionID == "" {
		return uuid.Nil, false
	}
	userID, ok := h.sessionStore.Get(sessionID)
	if !ok {
		return uuid.Nil, false
	}
	u, err := uuid.Parse(userID)
	if err != nil {
		return uuid.Nil, false
	}
	return u, true
}

func (h *ApplicationHandler) requireUser(c fiber.Ctx) (uuid.UUID, bool) {
	id, ok := h.userID(c)
	if !ok {
		c.Redirect().Status(303).To("/login")
	}
	return id, ok
}

func (h *ApplicationHandler) listPage(c fiber.Ctx) error {
	if _, ok := h.requireUser(c); !ok {
		return nil
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return pages.Applications().Render(c.Context(), c.Response().BodyWriter())
}

func (h *ApplicationHandler) listDataTables(c fiber.Ctx) error {
	userID, ok := h.userID(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}
	p := repository.ParseDataTableParams(c)
	draw, total, filtered, data, err := h.repo.ListDataTables(c.Context(), userID, p)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	c.Set("Content-Type", "application/json")
	return c.JSON(fiber.Map{
		"draw":            draw,
		"recordsTotal":    total,
		"recordsFiltered": filtered,
		"data":            data,
	})
}

func (h *ApplicationHandler) newForm(c fiber.Ctx) error {
	if _, ok := h.requireUser(c); !ok {
		return nil
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return partials.ApplicationForm(model.ApplicationInput{}, h.csrfToken(c)).Render(c.Context(), c.Response().BodyWriter())
}

func (h *ApplicationHandler) create(c fiber.Ctx) error {
	userID, ok := h.requireUser(c)
	if !ok {
		return nil
	}
	var input model.ApplicationInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).SendString("input tidak valid")
	}
	if err := input.Validate(); err != nil {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return partials.ApplicationFormError(input, h.csrfToken(c), err).Render(c.Context(), c.Response().BodyWriter())
	}
	app, err := h.repo.Create(c.Context(), input, userID)
	if err != nil {
		return c.Status(500).SendString("gagal menyimpan")
	}
	_ = app
	c.Set("HX-Trigger", "refreshTable, closeModal")
	return c.SendString("")
}

func (h *ApplicationHandler) editForm(c fiber.Ctx) error {
	userID, ok := h.requireUser(c)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("id tidak valid")
	}
	app, err := h.repo.GetByID(c.Context(), userID, id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return c.Status(404).SendString("tidak ditemukan")
		}
		return c.Status(500).SendString("gagal memuat")
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return partials.ApplicationEditForm(toInput(app), id.String(), h.csrfToken(c)).Render(c.Context(), c.Response().BodyWriter())
}

func (h *ApplicationHandler) update(c fiber.Ctx) error {
	userID, ok := h.requireUser(c)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("id tidak valid")
	}
	var input model.ApplicationInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(400).SendString("input tidak valid")
	}
	if err := input.Validate(); err != nil {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return partials.ApplicationEditFormError(input, id.String(), h.csrfToken(c), err).Render(c.Context(), c.Response().BodyWriter())
	}
	app, err := h.repo.Update(c.Context(), input, userID, id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return c.Status(404).SendString("tidak ditemukan")
		}
		return c.Status(500).SendString("gagal update")
	}
	_ = app
	c.Set("HX-Trigger", "refreshTable, closeModal")
	return c.SendString("")
}

func (h *ApplicationHandler) updateStatus(c fiber.Ctx) error {
	userID, ok := h.requireUser(c)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("id tidak valid")
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return c.Status(400).SendString("input tidak valid")
	}
	app, err := h.repo.UpdateStatus(c.Context(), userID, id, body.Status)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return c.Status(404).SendString("tidak ditemukan")
		}
		if errors.Is(err, model.ErrInvalidStatus) {
			return c.Status(400).SendString(err.Error())
		}
		return c.Status(500).SendString("gagal update status")
	}
	c.Set("HX-Trigger", "notifyStatus")
	return c.JSON(fiber.Map{
		"status":      app.Status,
		"badge_class": model.BadgeClass(app.Status),
	})
}

func (h *ApplicationHandler) delete(c fiber.Ctx) error {
	userID, ok := h.requireUser(c)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("id tidak valid")
	}
	if err := h.repo.Delete(c.Context(), userID, id); err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return c.Status(404).SendString("tidak ditemukan")
		}
		return c.Status(500).SendString("gagal hapus")
	}
	c.Set("HX-Trigger", "refreshTable")
	return c.SendString("")
}

func (h *ApplicationHandler) detail(c fiber.Ctx) error {
	userID, ok := h.requireUser(c)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("id tidak valid")
	}
	app, err := h.repo.GetByID(c.Context(), userID, id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return c.Status(404).SendString("tidak ditemukan")
		}
		return c.Status(500).SendString("gagal memuat")
	}
	logs, err := h.logs.ListLogs(c.Context(), id)
	if err != nil {
		return c.Status(500).SendString("gagal memuat log")
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.SendString(partials.RenderDetail(*app, logs))
}

func (h *ApplicationHandler) addLog(c fiber.Ctx) error {
	userID, ok := h.requireUser(c)
	if !ok {
		return nil
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("id tidak valid")
	}
	if _, err := h.repo.GetByID(c.Context(), userID, id); err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return c.Status(404).SendString("tidak ditemukan")
		}
		return c.Status(500).SendString("gagal memuat")
	}

	var body struct {
		EventType   string  `json:"event_type"`
		Description string  `json:"description"`
		ScheduledAt *string `json:"scheduled_at"`
	}
	if err := c.Bind().JSON(&body); err != nil {
		return c.Status(400).SendString("input tidak valid")
	}
	if !model.ValidEventType(body.EventType) {
		return c.Status(400).SendString("event_type tidak valid")
	}
	if strings.TrimSpace(body.Description) == "" {
		return c.Status(400).SendString("description wajib diisi")
	}

	var scheduled *time.Time
	if body.ScheduledAt != nil && strings.TrimSpace(*body.ScheduledAt) != "" {
		t, err := time.Parse(time.RFC3339, *body.ScheduledAt)
		if err != nil {
			return c.Status(400).SendString("scheduled_at tidak valid")
		}
		scheduled = &t
	}
	if err := h.logs.CreateLog(c.Context(), id, body.EventType, body.Description, scheduled); err != nil {
		return c.Status(500).SendString("gagal menambah log")
	}
	c.Set("HX-Trigger", "refreshTable, closeModal")
	return c.SendString("")
}

func toInput(a *model.Application) model.ApplicationInput {
	appliedDate := ""
	if a.AppliedDate != nil {
		appliedDate = a.AppliedDate.Format("2006-01-02")
	}
	salaryMin, salaryMax := a.SalaryMin, a.SalaryMax
	return model.ApplicationInput{
		CompanyName: a.CompanyName, JobTitle: a.JobTitle, JobURL: a.JobURL,
		Platform: a.Platform, WorkMode: a.WorkMode, Location: a.Location,
		SalaryMin: salaryMin, SalaryMax: salaryMax, Status: a.Status,
		AppliedDate: &appliedDate, ResumeURL: a.ResumeURL, Notes: a.Notes,
	}
}
