package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"jobtrack/internal/model"
)

type LogsRepository interface {
	CreateLog(ctx context.Context, applicationID uuid.UUID, eventType, description string, scheduledAt *time.Time) error
	ListLogs(ctx context.Context, applicationID uuid.UUID) ([]model.ApplicationLog, error)
}

type logsRepo struct {
	db *pgxpool.Pool
}

func NewLogsRepository(db *pgxpool.Pool) LogsRepository {
	return &logsRepo{db: db}
}

func (r *logsRepo) CreateLog(ctx context.Context, applicationID uuid.UUID, eventType, description string, scheduledAt *time.Time) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO application_logs (application_id, event_type, description, scheduled_at)
		VALUES ($1, $2, $3, $4)
	`, applicationID, eventType, description, scheduledAt)
	return err
}

func (r *logsRepo) ListLogs(ctx context.Context, applicationID uuid.UUID) ([]model.ApplicationLog, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, application_id, event_type, description, scheduled_at, created_at
		FROM application_logs
		WHERE application_id = $1
		ORDER BY created_at DESC
	`, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.ApplicationLog
	for rows.Next() {
		var l model.ApplicationLog
		if err := rows.Scan(&l.ID, &l.ApplicationID, &l.EventType, &l.Description, &l.ScheduledAt, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
