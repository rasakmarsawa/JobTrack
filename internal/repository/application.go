package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"jobtrack/internal/model"
)

type ApplicationRepository interface {
	Create(ctx context.Context, input model.ApplicationInput, userID uuid.UUID) (*model.Application, error)
	GetByID(ctx context.Context, userID, id uuid.UUID) (*model.Application, error)
	Update(ctx context.Context, input model.ApplicationInput, userID, id uuid.UUID) (*model.Application, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	UpdateStatus(ctx context.Context, userID, id uuid.UUID, status string) (*model.Application, error)
	ListDataTables(ctx context.Context, userID uuid.UUID, p DataTableParams) (int, int, int, []model.Application, error)
}

type applicationRepo struct {
	db *pgxpool.Pool
}

func NewApplicationRepository(db *pgxpool.Pool) ApplicationRepository {
	return &applicationRepo{db: db}
}

func scanApp(row pgx.Row) (*model.Application, error) {
	var a model.Application
	var appliedDate *time.Time
	err := row.Scan(
		&a.ID, &a.UserID, &a.CompanyName, &a.JobTitle, &a.JobURL, &a.Platform,
		&a.WorkMode, &a.Location, &a.SalaryMin, &a.SalaryMax, &a.Status,
		&appliedDate, &a.ResumeURL, &a.Notes, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.AppliedDate = appliedDate
	return &a, nil
}

func (r *applicationRepo) Create(ctx context.Context, input model.ApplicationInput, userID uuid.UUID) (*model.Application, error) {
	appliedDate, err := parseDatePtr(input.AppliedDate)
	if err != nil {
		return nil, err
	}
	var a model.Application
	err = r.db.QueryRow(ctx, `
		INSERT INTO job_applications
			(user_id, company_name, job_title, job_url, platform, work_mode, location,
			 salary_min, salary_max, status, applied_date, resume_url, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, user_id, company_name, job_title, job_url, platform, work_mode,
		          location, salary_min, salary_max, status, applied_date, resume_url, notes,
		          created_at, updated_at
	`, userID, input.CompanyName, input.JobTitle, input.JobURL, input.Platform,
		input.WorkMode, input.Location, input.SalaryMin, input.SalaryMax, input.Status,
		appliedDate, input.ResumeURL, input.Notes,
	).Scan(
		&a.ID, &a.UserID, &a.CompanyName, &a.JobTitle, &a.JobURL, &a.Platform,
		&a.WorkMode, &a.Location, &a.SalaryMin, &a.SalaryMax, &a.Status,
		&a.AppliedDate, &a.ResumeURL, &a.Notes, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *applicationRepo) GetByID(ctx context.Context, userID, id uuid.UUID) (*model.Application, error) {
	var a model.Application
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, company_name, job_title, job_url, platform, work_mode,
		       location, salary_min, salary_max, status, applied_date, resume_url, notes,
		       created_at, updated_at
		FROM job_applications
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&a.ID, &a.UserID, &a.CompanyName, &a.JobTitle, &a.JobURL, &a.Platform,
		&a.WorkMode, &a.Location, &a.SalaryMin, &a.SalaryMax, &a.Status,
		&a.AppliedDate, &a.ResumeURL, &a.Notes, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (r *applicationRepo) Update(ctx context.Context, input model.ApplicationInput, userID, id uuid.UUID) (*model.Application, error) {
	appliedDate, err := parseDatePtr(input.AppliedDate)
	if err != nil {
		return nil, err
	}
	var a model.Application
	err = r.db.QueryRow(ctx, `
		UPDATE job_applications
		SET company_name=$3, job_title=$4, job_url=$5, platform=$6, work_mode=$7,
		    location=$8, salary_min=$9, salary_max=$10, status=$11, applied_date=$12,
		    resume_url=$13, notes=$14, updated_at=NOW()
		WHERE id=$1 AND user_id=$2
		RETURNING id, user_id, company_name, job_title, job_url, platform, work_mode,
		          location, salary_min, salary_max, status, applied_date, resume_url, notes,
		          created_at, updated_at
	`, id, userID, input.CompanyName, input.JobTitle, input.JobURL, input.Platform,
		input.WorkMode, input.Location, input.SalaryMin, input.SalaryMax, input.Status,
		appliedDate, input.ResumeURL, input.Notes,
	).Scan(
		&a.ID, &a.UserID, &a.CompanyName, &a.JobTitle, &a.JobURL, &a.Platform,
		&a.WorkMode, &a.Location, &a.SalaryMin, &a.SalaryMax, &a.Status,
		&a.AppliedDate, &a.ResumeURL, &a.Notes, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (r *applicationRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM job_applications WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *applicationRepo) UpdateStatus(ctx context.Context, userID, id uuid.UUID, status string) (*model.Application, error) {
	if _, ok := model.ValidStatuses[status]; !ok {
		return nil, model.ErrInvalidStatus
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var oldStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM job_applications WHERE id=$1 AND user_id=$2`, id, userID).Scan(&oldStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	if oldStatus == status {
		var a model.Application
		if err := tx.QueryRow(ctx, `
			SELECT id, user_id, company_name, job_title, job_url, platform, work_mode,
			       location, salary_min, salary_max, status, applied_date, resume_url, notes,
			       created_at, updated_at
			FROM job_applications WHERE id=$1 AND user_id=$2
		`, id, userID).Scan(
			&a.ID, &a.UserID, &a.CompanyName, &a.JobTitle, &a.JobURL, &a.Platform,
			&a.WorkMode, &a.Location, &a.SalaryMin, &a.SalaryMax, &a.Status,
			&a.AppliedDate, &a.ResumeURL, &a.Notes, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		return &a, nil
	}

	var a model.Application
	err = tx.QueryRow(ctx, `
		UPDATE job_applications SET status=$3, updated_at=NOW()
		WHERE id=$1 AND user_id=$2
		RETURNING id, user_id, company_name, job_title, job_url, platform, work_mode,
		          location, salary_min, salary_max, status, applied_date, resume_url, notes,
		          created_at, updated_at
	`, id, userID, status).Scan(
		&a.ID, &a.UserID, &a.CompanyName, &a.JobTitle, &a.JobURL, &a.Platform,
		&a.WorkMode, &a.Location, &a.SalaryMin, &a.SalaryMax, &a.Status,
		&a.AppliedDate, &a.ResumeURL, &a.Notes, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO application_logs (application_id, event_type, description)
		VALUES ($1, $2, $3)
	`, id, model.EventStatusChange, fmt.Sprintf("Status berubah dari %s ke %s", oldStatus, status)); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &a, nil
}

func parseDatePtr(s *string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		return nil, errors.New("format applied_date harus YYYY-MM-DD")
	}
	return &t, nil
}

func (r *applicationRepo) ListDataTables(ctx context.Context, userID uuid.UUID, p DataTableParams) (int, int, int, []model.Application, error) {
	var total, filtered int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM job_applications WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return 0, 0, 0, nil, err
	}

	idx := 2
	where := "user_id=$1"
	args := []any{userID}
	if p.Status != "" {
		args = append(args, p.Status)
		where += fmt.Sprintf(" AND status=$%d", idx)
		idx++
	}
	if p.Platform != "" {
		args = append(args, "%"+p.Platform+"%")
		where += fmt.Sprintf(" AND platform ILIKE $%d", idx)
		idx++
	}
	if p.Search != "" {
		args = append(args, "%"+p.Search+"%")
		where += fmt.Sprintf(" AND (company_name ILIKE $%d OR job_title ILIKE $%d)", idx, idx+1)
		args = append(args, "%"+p.Search+"%")
		idx += 2
	}

	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM job_applications WHERE `+where, args...).Scan(&filtered); err != nil {
		return 0, 0, 0, nil, err
	}

	limitIdx := idx
	offsetIdx := idx + 1
	args = append(args, p.Length, p.Start)

	query := `SELECT id, user_id, company_name, job_title, job_url, platform, work_mode,
		         location, salary_min, salary_max, status, applied_date, resume_url, notes,
		         created_at, updated_at
		  FROM job_applications
		  WHERE ` + where + ` ` + p.OrderClause() + fmt.Sprintf(" LIMIT $%d OFFSET $%d", limitIdx, offsetIdx)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return 0, 0, 0, nil, err
	}
	defer rows.Close()

	var data []model.Application
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return 0, 0, 0, nil, err
		}
		data = append(data, *a)
	}
	return p.Draw, total, filtered, data, rows.Err()
}

var _ = uuid.Nil
