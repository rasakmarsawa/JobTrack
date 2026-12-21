package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"jobtrack/internal/middleware"
	"jobtrack/internal/model"
	"jobtrack/internal/repository"
)

type mockDashboardRepo struct {
	kpi          model.KPI
	schedules    []model.UpcomingSchedule
	statusChart  []model.StatusChart
	monthlyTrend []model.MonthlyTrend
}

func (m *mockDashboardRepo) GetKPI(ctx context.Context, userID string) (model.KPI, error) {
	return m.kpi, nil
}
func (m *mockDashboardRepo) GetUpcomingSchedules(ctx context.Context, userID string) ([]model.UpcomingSchedule, error) {
	return m.schedules, nil
}
func (m *mockDashboardRepo) GetStatusChart(ctx context.Context, userID string) ([]model.StatusChart, error) {
	return m.statusChart, nil
}
func (m *mockDashboardRepo) GetMonthlyTrend(ctx context.Context, userID string) ([]model.MonthlyTrend, error) {
	return m.monthlyTrend, nil
}

func newDashboardApp(repo repository.DashboardRepository) (*fiber.App, string) {
	app := fiber.New()
	sessionStore := middleware.NewSessionStore()
	sessionID := sessionStore.Create("user-1", time.Hour)
	h := NewDashboardHandler(repo, sessionStore)
	h.RegisterRoutes(app)
	return app, sessionID
}

func dashboardReq(path, sessionID string) *http.Request {
	req := httptest.NewRequest("GET", path, nil)
	if sessionID != "" {
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName(), Value: sessionID})
	}
	return req
}

func TestDashboardKPI(t *testing.T) {
	repo := &mockDashboardRepo{kpi: model.KPI{Total: 10, ProsesInterview: 4, Offer: 2, Ditolak: 1}}
	app, sessionID := newDashboardApp(repo)
	resp, err := app.Test(dashboardReq("/dashboard", sessionID))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("dashboard = %d, want 200", resp.StatusCode)
	}
	body := readBody(t, resp)
	for _, want := range []string{"10", "4", "2", "1"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body tidak mengandung %q", want)
		}
	}
}

func TestDashboardRedirectsWithoutSession(t *testing.T) {
	repo := &mockDashboardRepo{}
	app, _ := newDashboardApp(repo)
	resp, err := app.Test(dashboardReq("/dashboard", ""))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 303 {
		t.Fatalf("no session = %d, want 303", resp.StatusCode)
	}
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
