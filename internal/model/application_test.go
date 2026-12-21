package model

import (
	"testing"
)

func TestValidateApplication(t *testing.T) {
	valid := func() ApplicationInput {
		return ApplicationInput{CompanyName: "ACME", JobTitle: "Dev", Status: "Applied"}
	}

	tests := []struct {
		name    string
		mutate  func(*ApplicationInput)
		wantErr bool
	}{
		{"valid", func(i *ApplicationInput) {}, false},
		{"missing company", func(i *ApplicationInput) { i.CompanyName = " " }, true},
		{"missing title", func(i *ApplicationInput) { i.JobTitle = "" }, true},
		{"invalid status", func(i *ApplicationInput) { i.Status = "Bogus" }, true},
		{"invalid work mode", func(i *ApplicationInput) { i.WorkMode = "Telework" }, true},
		{"salary reversed", func(i *ApplicationInput) {
			min, max := int64(100), int64(50)
			i.SalaryMin, i.SalaryMax = &min, &max
		}, true},
		{"bad url", func(i *ApplicationInput) { i.JobURL = "notaurl" }, true},
		{"valid url", func(i *ApplicationInput) { i.JobURL = "https://acme.com/j/1" }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid()
			tt.mutate(&in)
			err := in.Validate()
			if tt.wantErr && err == nil {
				t.Fatalf("harus menghasilkan error untuk %s", tt.name)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("tidak boleh error untuk %s: %v", tt.name, err)
			}
		})
	}
}

func TestBadgeClass(t *testing.T) {
	cases := map[string]string{
		"Wishlist":        "secondary",
		"Applied":         "info",
		"Screening":       "primary",
		"Offer":           "success",
		"Rejected":        "danger",
		"Withdrawn":       "dark",
		"Ghosted":         "dark",
		"Interview HR":    "warning",
		"Bogus":           "secondary",
	}
	for status, want := range cases {
		if got := BadgeClass(status); got != want {
			t.Errorf("BadgeClass(%q) = %q, want %q", status, got, want)
		}
	}
}

func TestValidStatusesContainsAll(t *testing.T) {
	for _, s := range StatusOrder {
		if _, ok := ValidStatuses[s]; !ok {
			t.Errorf("status %q tidak ada di ValidStatuses", s)
		}
	}
}
