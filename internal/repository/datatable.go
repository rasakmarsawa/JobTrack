package repository

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
)

type DataTableParams struct {
	Draw        int
	Start       int
	Length      int
	Search      string
	Status      string
	Platform    string
	OrderColumn string
	OrderDir    string
}

var dataTableColumns = map[int]string{
	0: "company_name",
	1: "job_title",
	2: "status",
	3: "platform",
	4: "applied_date",
}

func ParseDataTableParams(c fiber.Ctx) DataTableParams {
	parseInt := func(key string, def int) int {
		v := c.Query(key)
		if v == "" {
			return def
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return def
		}
		return n
	}

	p := DataTableParams{
		Draw:     parseInt("draw", 0),
		Start:    parseInt("start", 0),
		Length:   parseInt("length", 10),
		Search:   c.Query("search[value]"),
		Status:   c.Query("status"),
		Platform: c.Query("platform"),
		OrderDir: c.Query("order[0][dir]"),
	}

	orderCol := parseInt("order[0][column]", -1)
	if orderCol >= 0 {
		if col, ok := dataTableColumns[orderCol]; ok {
			p.OrderColumn = col
		}
	}
	if p.OrderColumn == "" {
		p.OrderColumn = "created_at"
	}
	if p.OrderDir != "asc" {
		p.OrderDir = "desc"
	}
	if p.Length == 0 {
		p.Length = 10
	}
	if p.Length > 100 {
		p.Length = 100
	}
	return p
}

// WhereClause returns the WHERE clause (without leading "WHERE") and the args.
func (p DataTableParams) WhereClause() (string, []any) {
	conds := []string{"1=1"}
	args := []any{}
	if p.Status != "" {
		args = append(args, p.Status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	if p.Platform != "" {
		args = append(args, "%"+p.Platform+"%")
		conds = append(conds, fmt.Sprintf("platform ILIKE $%d", len(args)))
	}
	if p.Search != "" {
		args = append(args, "%"+p.Search+"%")
		conds = append(conds, fmt.Sprintf("(company_name ILIKE $%d OR job_title ILIKE $%d)", len(args), len(args)+1))
		args = append(args, "%"+p.Search+"%")
	}
	return strings.Join(conds, " AND "), args
}

func (p DataTableParams) OrderClause() string {
	return fmt.Sprintf("ORDER BY %s %s", p.OrderColumn, p.OrderDir)
}
