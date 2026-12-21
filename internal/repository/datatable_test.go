package repository

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func parseViaApp(t *testing.T, query string) DataTableParams {
	t.Helper()
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		c.JSON(ParseDataTableParams(c))
		return nil
	})
	req := httptest.NewRequest("GET", "/?"+query, nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	var p DataTableParams
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseDataTableDefaults(t *testing.T) {
	p := parseViaApp(t, "")
	if p.Length != 10 || p.Start != 0 || p.Draw != 0 {
		t.Errorf("defaults = %+v", p)
	}
	if p.OrderColumn != "created_at" || p.OrderDir != "desc" {
		t.Errorf("default order = %s %s", p.OrderColumn, p.OrderDir)
	}
}

func TestParseDataTablePagination(t *testing.T) {
	p := parseViaApp(t, "draw=3&start=20&length=25")
	if p.Draw != 3 || p.Start != 20 || p.Length != 25 {
		t.Errorf("got %+v", p)
	}
}

func TestParseDataTableLengthCap(t *testing.T) {
	p := parseViaApp(t, "length=500")
	if p.Length != 100 {
		t.Errorf("length = %d, want 100", p.Length)
	}
}

func TestParseDataTableOrderWhitelist(t *testing.T) {
	p := parseViaApp(t, "order[0][column]=3&order[0][dir]=asc")
	if p.OrderColumn != "platform" || p.OrderDir != "asc" {
		t.Errorf("order = %s %s", p.OrderColumn, p.OrderDir)
	}
	// invalid column index falls back to created_at
	p = parseViaApp(t, "order[0][column]=99")
	if p.OrderColumn != "created_at" {
		t.Errorf("invalid column order = %s, want created_at", p.OrderColumn)
	}
	// invalid dir falls back to desc
	p = parseViaApp(t, "order[0][column]=2&order[0][dir]=sideways")
	if p.OrderDir != "desc" {
		t.Errorf("invalid dir = %s, want desc", p.OrderDir)
	}
}

func TestWhereClauseFilters(t *testing.T) {
	p := DataTableParams{Status: "Offer", Platform: "LinkedIn", Search: "go", OrderColumn: "created_at", OrderDir: "asc"}
	where, args := p.WhereClause()
	if where == "" {
		t.Fatal("where kosong")
	}
	if len(args) != 4 {
		t.Errorf("args count = %d, want 4", len(args))
	}
	// whitelist: kolom sorting dari user tidak boleh keluar dari whitelist
	if p.OrderColumn != "created_at" {
		t.Errorf("order column = %s", p.OrderColumn)
	}
}
