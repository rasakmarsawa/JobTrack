package model

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidStatus = errors.New("status tidak valid")
var ErrNotFound = errors.New("data tidak ditemukan")

var ValidStatuses = map[string]string{
	"Wishlist":       "secondary",
	"Applied":        "info",
	"Screening":      "primary",
	"Assessment":     "primary",
	"Interview HR":   "warning",
	"Interview User": "warning",
	"Offer":          "success",
	"Rejected":       "danger",
	"Withdrawn":      "dark",
	"Ghosted":        "dark",
}

var StatusOrder = []string{
	"Wishlist",
	"Applied",
	"Screening",
	"Assessment",
	"Interview HR",
	"Interview User",
	"Offer",
	"Rejected",
	"Withdrawn",
	"Ghosted",
}

var validWorkModes = map[string]bool{
	"Remote":  true,
	"Hybrid":  true,
	"On-site": true,
}

type Application struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	CompanyName string     `json:"company_name"`
	JobTitle    string     `json:"job_title"`
	JobURL      string     `json:"job_url"`
	Platform    string     `json:"platform"`
	WorkMode    string     `json:"work_mode"`
	Location    string     `json:"location"`
	SalaryMin   *int64     `json:"salary_min"`
	SalaryMax   *int64     `json:"salary_max"`
	Status      string     `json:"status"`
	AppliedDate *time.Time `json:"applied_date"`
	ResumeURL   string     `json:"resume_url"`
	Notes       string     `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ApplicationInput struct {
	CompanyName string `form:"company_name"`
	JobTitle    string `form:"job_title"`
	JobURL      string `form:"job_url"`
	Platform    string `form:"platform"`
	WorkMode    string `form:"work_mode"`
	Location    string `form:"location"`
	SalaryMin   *int64 `form:"salary_min"`
	SalaryMax   *int64 `form:"salary_max"`
	Status      string `form:"status"`
	AppliedDate *string `form:"applied_date"`
	ResumeURL   string `form:"resume_url"`
	Notes       string `form:"notes"`
}

func (i *ApplicationInput) Validate() error {
	required := map[string]string{
		"company_name": i.CompanyName,
		"job_title":    i.JobTitle,
	}
	for field, v := range required {
		if strings.TrimSpace(v) == "" {
			return errors.New(field + " wajib diisi")
		}
	}
	if _, ok := ValidStatuses[i.Status]; !ok {
		return ErrInvalidStatus
	}
	if i.WorkMode != "" && !validWorkModes[i.WorkMode] {
		return errors.New("work_mode tidak valid")
	}
	if i.SalaryMin != nil && i.SalaryMax != nil && *i.SalaryMin > *i.SalaryMax {
		return errors.New("salary_min tidak boleh lebih besar dari salary_max")
	}
	if i.JobURL != "" {
		u, err := url.ParseRequestURI(i.JobURL)
		if err != nil || !strings.HasPrefix(u.Scheme, "http") {
			return errors.New("job_url tidak valid")
		}
	}
	return nil
}

func BadgeClass(status string) string {
	if color, ok := ValidStatuses[status]; ok {
		return color
	}
	return "secondary"
}
