package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"jobtrack/internal/middleware"
	"jobtrack/internal/model"
	"jobtrack/internal/repository"
)

type mockAppRepo struct {
	apps map[uuid.UUID]*model.Application
	logs map[uuid.UUID][]model.ApplicationLog
}

func newMockAppRepo() *mockAppRepo {
	return &mockAppRepo{apps: map[uuid.UUID]*model.Application{}, logs: map[uuid.UUID][]model.ApplicationLog{}}
}

func (m *mockAppRepo) CreateLog(ctx context.Context, applicationID uuid.UUID, eventType, description string, scheduledAt *time.Time) error {
	m.logs[applicationID] = append(m.logs[applicationID], model.ApplicationLog{
		ID: uuid.New(), ApplicationID: applicationID, EventType: eventType,
		Description: description, ScheduledAt: scheduledAt, CreatedAt: time.Now(),
	})
	return nil
}

func (m *mockAppRepo) ListLogs(ctx context.Context, applicationID uuid.UUID) ([]model.ApplicationLog, error) {
	return m.logs[applicationID], nil
}

func (m *mockAppRepo) Create(ctx context.Context, input model.ApplicationInput, userID uuid.UUID) (*model.Application, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	id := uuid.New()
	now := time.Now()
	applied := input.AppliedDate
	var ad *time.Time
	if applied != nil {
		if t, err := time.Parse("2006-01-02", *applied); err == nil {
			ad = &t
		}
	}
	a := &model.Application{
		ID: id, UserID: userID, CompanyName: input.CompanyName, JobTitle: input.JobTitle,
		JobURL: input.JobURL, Platform: input.Platform, WorkMode: input.WorkMode,
		Location: input.Location, SalaryMin: input.SalaryMin, SalaryMax: input.SalaryMax,
		Status: input.Status, AppliedDate: ad, ResumeURL: input.ResumeURL, Notes: input.Notes,
		CreatedAt: now, UpdatedAt: now,
	}
	m.apps[id] = a
	return a, nil
}

func (m *mockAppRepo) GetByID(ctx context.Context, userID, id uuid.UUID) (*model.Application, error) {
	a, ok := m.apps[id]
	if !ok || a.UserID != userID {
		return nil, model.ErrNotFound
	}
	return a, nil
}

func (m *mockAppRepo) Update(ctx context.Context, input model.ApplicationInput, userID, id uuid.UUID) (*model.Application, error) {
	a, ok := m.apps[id]
	if !ok || a.UserID != userID {
		return nil, model.ErrNotFound
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	a.CompanyName = input.CompanyName
	a.JobTitle = input.JobTitle
	a.Status = input.Status
	a.Notes = input.Notes
	a.UpdatedAt = time.Now()
	return a, nil
}

func (m *mockAppRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	a, ok := m.apps[id]
	if !ok || a.UserID != userID {
		return model.ErrNotFound
	}
	delete(m.apps, id)
	return nil
}

func (m *mockAppRepo) UpdateStatus(ctx context.Context, userID, id uuid.UUID, status string) (*model.Application, error) {
	if _, ok := model.ValidStatuses[status]; !ok {
		return nil, model.ErrInvalidStatus
	}
	a, ok := m.apps[id]
	if !ok || a.UserID != userID {
		return nil, model.ErrNotFound
	}
	oldStatus := a.Status
	a.Status = status
	a.UpdatedAt = time.Now()
	m.logs[id] = append(m.logs[id], model.ApplicationLog{
		ID: uuid.New(), ApplicationID: id, EventType: model.EventStatusChange,
		Description: fmt.Sprintf("Status berubah dari %s ke %s", oldStatus, status), CreatedAt: time.Now(),
	})
	return a, nil
}

func (m *mockAppRepo) ListDataTables(ctx context.Context, userID uuid.UUID, p repository.DataTableParams) (int, int, int, []model.Application, error) {
	var filtered []model.Application
	for _, a := range m.apps {
		if a.UserID != userID {
			continue
		}
		if p.Status != "" && a.Status != p.Status {
			continue
		}
		if p.Platform != "" && !strings.Contains(strings.ToLower(a.Platform), strings.ToLower(p.Platform)) {
			continue
		}
		if p.Search != "" {
			needle := strings.ToLower(p.Search)
			if !strings.Contains(strings.ToLower(a.CompanyName), needle) && !strings.Contains(strings.ToLower(a.JobTitle), needle) {
				continue
			}
		}
		filtered = append(filtered, *a)
	}
	total := len(m.apps)
	totalFiltered := len(filtered)
	sort.Slice(filtered, func(i, j int) bool {
		var vi, vj string
		switch p.OrderColumn {
		case "company_name":
			vi, vj = filtered[i].CompanyName, filtered[j].CompanyName
		case "job_title":
			vi, vj = filtered[i].JobTitle, filtered[j].JobTitle
		case "status":
			vi, vj = filtered[i].Status, filtered[j].Status
		case "platform":
			vi, vj = filtered[i].Platform, filtered[j].Platform
		default:
			vi = fmt.Sprint(filtered[i].CreatedAt.Unix())
			vj = fmt.Sprint(filtered[j].CreatedAt.Unix())
		}
		if p.OrderDir == "asc" {
			return vi < vj
		}
		return vi > vj
	})
	if p.Start >= len(filtered) {
		filtered = nil
	} else {
		end := p.Start + p.Length
		if end > len(filtered) {
			end = len(filtered)
		}
		filtered = filtered[p.Start:end]
	}
	return p.Draw, total, totalFiltered, filtered, nil
}

var _ repository.ApplicationRepository = (*mockAppRepo)(nil)

func newAppTestApp(repo *mockAppRepo, userID uuid.UUID) (*fiber.App, string) {
	app := fiber.New()
	ss := middleware.NewSessionStore()
	sessionID := ss.Create(userID.String(), time.Hour)
	h := NewApplicationHandler(repo, repo, ss, middleware.NewCSRFStore())
	h.RegisterRoutes(app)
	return app, sessionID
}

func reqWithCookie(method, path, sessionID string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, path, body)
	if sessionID != "" {
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName(), Value: sessionID})
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return req
}

func readAppBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func seedApp(repo *mockAppRepo, userID uuid.UUID, status string) *model.Application {
	a, err := repo.Create(context.Background(), model.ApplicationInput{
		CompanyName: "ACME", JobTitle: "Go Dev", Status: status, AppliedDate: ptrStr("2026-01-01"),
	}, userID)
	if err != nil {
		panic(err)
	}
	return a
}

func ptrStr(s string) *string { return &s }

func TestListPageRequiresSession(t *testing.T) {
	app, _ := newAppTestApp(newMockAppRepo(), uuid.New())
	resp, err := app.Test(reqWithCookie("GET", "/applications", "", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 303 {
		t.Fatalf("no session = %d, want 303", resp.StatusCode)
	}
}

func TestListPageOK(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	resp, err := app.Test(reqWithCookie("GET", "/applications", sid, nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("list page = %d, want 200", resp.StatusCode)
	}
}

func TestListDataTablesJSONAndIsolation(t *testing.T) {
	repo := newMockAppRepo()
	uidA := uuid.New()
	uidB := uuid.New()
	seedApp(repo, uidA, "Applied")
	seedApp(repo, uidA, "Offer")
	seedApp(repo, uidB, "Rejected")

	app, sidA := newAppTestApp(repo, uidA)
	req := reqWithCookie("GET", "/api/applications?draw=1&start=0&length=10&order[0][column]=0&order[0][dir]=asc", sidA, nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("api = %d, want 200", resp.StatusCode)
	}
	var payload struct {
		Draw            int                 `json:"draw"`
		RecordsTotal    int                 `json:"recordsTotal"`
		RecordsFiltered int                 `json:"recordsFiltered"`
		Data            []model.Application `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Draw != 1 {
		t.Errorf("draw = %d", payload.Draw)
	}
	// isolation: user A sees only 2, not B's
	if payload.RecordsFiltered != 2 || len(payload.Data) != 2 {
		t.Errorf("filtered = %d, data = %d, want 2/2 (isolation)", payload.RecordsFiltered, len(payload.Data))
	}
	for _, a := range payload.Data {
		if a.UserID != uidA {
			t.Errorf("leak: app %d milik user lain", a.ID)
		}
	}
}

func TestCreateHTMX(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	app, sid := newAppTestApp(repo, uid)
	body := "company_name=Beta&job_title=Dev&status=Applied"
	resp, err := app.Test(reqWithCookie("POST", "/applications", sid, strings.NewReader(body)))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("create = %d, want 200", resp.StatusCode)
	}
	if trig := resp.Header.Get("HX-Trigger"); trig != "refreshTable, closeModal" {
		t.Errorf("HX-Trigger = %q", trig)
	}
	if len(repo.apps) != 1 {
		t.Errorf("apps = %d, want 1", len(repo.apps))
	}
}

func TestCreateValidationError(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	app, sid := newAppTestApp(repo, uid)
	resp, err := app.Test(reqWithCookie("POST", "/applications", sid, strings.NewReader("job_title=Dev&status=Applied")))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("create validation = %d, want 200", resp.StatusCode)
	}
	body := readAppBody(t, resp)
	if !strings.Contains(body, "company_name") {
		t.Errorf("error form tidak menampilkan field: %s", body[:200])
	}
	if len(repo.apps) != 0 {
		t.Errorf("tidak boleh membuat data saat validasi gagal")
	}
}

func TestUpdateHTMX(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	a := seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	body := "company_name=ACME-UPD&job_title=Dev&status=Offer"
	resp, err := app.Test(reqWithCookie("PUT", "/applications/"+a.ID.String(), sid, strings.NewReader(body)))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("update = %d, want 200", resp.StatusCode)
	}
	if trig := resp.Header.Get("HX-Trigger"); trig != "refreshTable, closeModal" {
		t.Errorf("HX-Trigger = %q", trig)
	}
	updated, _ := repo.GetByID(context.Background(), uid, a.ID)
	if updated.CompanyName != "ACME-UPD" || updated.Status != "Offer" {
		t.Errorf("data tidak terupdate: %+v", updated)
	}
}

func TestUpdateStatusQuick(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	a := seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	body := `{"status":"Offer"}`
	req := httptest.NewRequest("PATCH", "/applications/"+a.ID.String()+"/status", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName(), Value: sid})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var out struct {
		Status     string `json:"status"`
		BadgeClass string `json:"badge_class"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	if out.Status != "Offer" || out.BadgeClass != "success" {
		t.Errorf("status = %+v", out)
	}
	if trig := resp.Header.Get("HX-Trigger"); trig != "notifyStatus" {
		t.Errorf("HX-Trigger = %q", trig)
	}
}

func TestUpdateStatusInvalid(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	a := seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	req := httptest.NewRequest("PATCH", "/applications/"+a.ID.String()+"/status", strings.NewReader(`{"status":"Bogus"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName(), Value: sid})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("invalid status = %d, want 400", resp.StatusCode)
	}
}

func TestDelete(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	a := seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	resp, err := app.Test(reqWithCookie("DELETE", "/applications/"+a.ID.String(), sid, nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("delete = %d, want 200", resp.StatusCode)
	}
	if trig := resp.Header.Get("HX-Trigger"); trig != "refreshTable" {
		t.Errorf("HX-Trigger = %q", trig)
	}
	if _, err := repo.GetByID(context.Background(), uid, a.ID); err == nil {
		t.Errorf("app seharusnya terhapus")
	}
}

func TestIsolationDeleteOtherUser(t *testing.T) {
	repo := newMockAppRepo()
	uidA := uuid.New()
	uidB := uuid.New()
	a := seedApp(repo, uidA, "Applied")
	app, sidB := newAppTestApp(repo, uidB)
	resp, err := app.Test(reqWithCookie("DELETE", "/applications/"+a.ID.String(), sidB, nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 404 {
		t.Fatalf("delete cross-user = %d, want 404", resp.StatusCode)
	}
	if _, err := repo.GetByID(context.Background(), uidA, a.ID); err != nil {
		t.Errorf("app user A tidak boleh terhapus: %v", err)
	}
}

func TestUpdateStatusCreatesLog(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	a := seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	req := httptest.NewRequest("PATCH", "/applications/"+a.ID.String()+"/status", strings.NewReader(`{"status":"Offer"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName(), Value: sid})
	if _, err := app.Test(req); err != nil {
		t.Fatal(err)
	}
	detailResp, err := app.Test(reqWithCookie("GET", "/applications/"+a.ID.String(), sid, nil))
	if err != nil {
		t.Fatal(err)
	}
	body := readAppBody(t, detailResp)
	if !strings.Contains(body, "Status berubah dari Applied ke Offer") {
		t.Errorf("timeline tidak memuat log status")
	}
}

func TestAddLog(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	a := seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	body := `{"event_type":"NOTE","description":"Tech stack: Go, Fiber"}`
	resp, err := app.Test(reqWithCookie("POST", "/applications/"+a.ID.String()+"/logs", sid, strings.NewReader(body)))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("add log = %d, want 200", resp.StatusCode)
	}
	if trig := resp.Header.Get("HX-Trigger"); trig != "refreshTable, closeModal" {
		t.Errorf("HX-Trigger = %q", trig)
	}
	logs, _ := repo.ListLogs(context.Background(), a.ID)
	if len(logs) != 1 || logs[0].EventType != model.EventNote || logs[0].Description != "Tech stack: Go, Fiber" {
		t.Errorf("logs = %+v", logs)
	}
}

func TestAddLogInvalidEventType(t *testing.T) {
	repo := newMockAppRepo()
	uid := uuid.New()
	a := seedApp(repo, uid, "Applied")
	app, sid := newAppTestApp(repo, uid)
	body := `{"event_type":"BOGUS","description":"x"}`
	resp, err := app.Test(reqWithCookie("POST", "/applications/"+a.ID.String()+"/logs", sid, strings.NewReader(body)))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("invalid event = %d, want 400", resp.StatusCode)
	}
}
