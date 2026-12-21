package partials

import (
	"fmt"
	"html"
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

func renderTimeline(logs []model.ApplicationLog) string {
	if len(logs) == 0 {
		return `<li class="list-group-item text-muted">Belum ada riwayat.</li>`
	}
	var b string
	for _, l := range logs {
		b += fmt.Sprintf(`<li class="list-group-item"><span class="badge badge-secondary">%s</span> %s<br /><small class="text-muted">%s</small></li>`,
			html.EscapeString(l.EventType),
			html.EscapeString(l.Description),
			l.CreatedAt.Format("2006-01-02 15:04"),
		)
	}
	return b
}

func RenderDetail(app model.Application, logs []model.ApplicationLog) string {
	return `<div class="card"><div class="card-header"><h5>` + html.EscapeString(app.CompanyName) + ` - ` + html.EscapeString(app.JobTitle) + `</h5></div><div class="card-body">` +
		`<p><strong>Status:</strong> <span class="badge badge-` + model.BadgeClass(app.Status) + `">` + html.EscapeString(app.Status) + `</span></p>` +
		`<p><strong>Platform:</strong> ` + html.EscapeString(app.Platform) + `</p>` +
		`<p><strong>Tipe Kerja:</strong> ` + html.EscapeString(app.WorkMode) + `</p>` +
		`<p><strong>Lokasi:</strong> ` + html.EscapeString(app.Location) + `</p>` +
		`<p><strong>Gaji:</strong> ` + salaryText(app) + `</p>` +
		`<p><strong>Tanggal Lamar:</strong> ` + formatDate(app.AppliedDate) + `</p>` +
		`<p><strong>Catatan:</strong> ` + html.EscapeString(app.Notes) + `</p>` +
		`<hr><h6><i class="bi bi-clock-history"></i> Riwayat</h6>` +
		`<ul class="list-group list-group-flush">` + renderTimeline(logs) + `</ul>` +
		`<form hx-post="/applications/` + app.ID.String() + `/logs" hx-target="#log-result" hx-swap="outerHTML">` +
		`<div id="log-result"></div>` +
		`<div class="form-group mt-2"><label>Tambahkan catatan / jadwal</label>` +
		`<input type="hidden" name="event_type" value="NOTE" />` +
		`<textarea name="description" class="form-control" required></textarea></div>` +
		`<div class="form-group mt-2"><label>Schedule (opsional, ISO 8601)</label>` +
		`<input type="text" name="scheduled_at" class="form-control" placeholder="2026-01-02T10:00:00Z" /></div>` +
		`<button type="submit" class="btn btn-sm btn-primary mt-2">Tambah</button></form>` +
		`</div></div>`
}
