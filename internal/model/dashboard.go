package model

import "time"

type KPI struct {
	Total           int `json:"total"`
	ProsesInterview int `json:"proses_interview"`
	Offer           int `json:"offer"`
	Ditolak         int `json:"ditolak"`
}

type UpcomingSchedule struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	CompanyName   string    `json:"company_name"`
	JobTitle      string    `json:"job_title"`
	EventType     string    `json:"event_type"`
	Description   string    `json:"description"`
	ScheduledAt   time.Time `json:"scheduled_at"`
}

type StatusChart struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type MonthlyTrend struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}
