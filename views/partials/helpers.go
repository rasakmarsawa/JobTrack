package partials

import (
	"time"

	"jobtrack/internal/model"
)

func formTitle(isNew bool) string {
	if isNew {
		return "Tambah Lamaran"
	}
	return "Edit Lamaran"
}

func salaryText(app model.Application) string {
	if app.SalaryMin == nil && app.SalaryMax == nil {
		return "-"
	}
	return "Tersedia"
}

func formatDate(d *time.Time) string {
	if d == nil {
		return "-"
	}
	return d.Format("2006-01-02")
}
