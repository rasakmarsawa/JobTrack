package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"jobtrack/internal/model"
)

type DashboardRepository interface {
	GetKPI(ctx context.Context, userID string) (model.KPI, error)
	GetUpcomingSchedules(ctx context.Context, userID string) ([]model.UpcomingSchedule, error)
	GetStatusChart(ctx context.Context, userID string) ([]model.StatusChart, error)
	GetMonthlyTrend(ctx context.Context, userID string) ([]model.MonthlyTrend, error)
}

type dashboardRepo struct {
	db *pgxpool.Pool
}

func NewDashboardRepository(db *pgxpool.Pool) DashboardRepository {
	return &dashboardRepo{db: db}
}

func (r *dashboardRepo) GetKPI(ctx context.Context, userID string) (model.KPI, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var kpi model.KPI
	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE TRUE) AS total,
			COUNT(*) FILTER (WHERE status IN ('Screening','Assessment','Interview HR','Interview User')) AS proses_interview,
			COUNT(*) FILTER (WHERE status = 'Offer') AS offer,
			COUNT(*) FILTER (WHERE status = 'Rejected') AS ditolak
		FROM job_applications
		WHERE user_id = $1
	`, userID).Scan(&kpi.Total, &kpi.ProsesInterview, &kpi.Offer, &kpi.Ditolak)
	if err != nil {
		return model.KPI{}, err
	}
	return kpi, nil
}

func (r *dashboardRepo) GetUpcomingSchedules(ctx context.Context, userID string) ([]model.UpcomingSchedule, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	now := time.Now()
	end := now.Add(7 * 24 * time.Hour)

	rows, err := r.db.Query(ctx, `
		SELECT l.id, l.application_id, a.company_name, a.job_title, l.event_type, l.description, l.scheduled_at
		FROM application_logs l
		JOIN job_applications a ON a.id = l.application_id
		WHERE a.user_id = $1
		  AND l.event_type = 'INTERVIEW'
		  AND l.scheduled_at IS NOT NULL
		  AND l.scheduled_at >= $2
		  AND l.scheduled_at <= $3
		ORDER BY l.scheduled_at ASC
		LIMIT 5
	`, userID, now, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.UpcomingSchedule
	for rows.Next() {
		var s model.UpcomingSchedule
		if err := rows.Scan(&s.ID, &s.ApplicationID, &s.CompanyName, &s.JobTitle, &s.EventType, &s.Description, &s.ScheduledAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *dashboardRepo) GetStatusChart(ctx context.Context, userID string) ([]model.StatusChart, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, `
		SELECT status, COUNT(*) FROM job_applications
		WHERE user_id = $1
		GROUP BY status
		ORDER BY status
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.StatusChart
	for rows.Next() {
		var s model.StatusChart
		if err := rows.Scan(&s.Status, &s.Count); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *dashboardRepo) GetMonthlyTrend(ctx context.Context, userID string) ([]model.MonthlyTrend, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, `
		SELECT to_char(created_at, 'YYYY-MM') AS month, COUNT(*)
		FROM job_applications
		WHERE user_id = $1
		GROUP BY month
		ORDER BY month
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.MonthlyTrend
	for rows.Next() {
		var m model.MonthlyTrend
		if err := rows.Scan(&m.Month, &m.Count); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
