package panel

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/page"

	"app/access"
	"app/models"
)

type invoiceStat struct {
	Deposits    float64
	Withdrawals float64
	GGR         float64
	Hold        float64
}

type invoicePayment struct {
	IntegrationID int64      `db:"integration_id"`
	Month         string     `db:"month"`
	PaidAt        *time.Time `db:"paid_at"`
}

func monthlyInvoicesPage() page.Page {
	return page.New("invoices", "Invoices").
		Icon("file-text").
		Group("Finance").
		Description("Monthly integration invoices, calculated live from Stats.").
		Can(func(r *web.Request) error {
			u := models.CurrentUser(r)
			if u == nil {
				return auth.Allow(false)
			}
			allowed, err := access.HasPermission(r, u.ID, "invoices.view")
			if err != nil {
				return err
			}
			return auth.Allow(allowed)
		}).
		Blocks(
			page.Table("Monthly invoices", invoiceRows).With(
				column.Text("integration").Sortable(),
				column.Text("month").Sortable(),
				column.Number("deposits"),
				column.Number("withdrawals"),
				column.Number("ggr"),
				column.Number("hold"),
				column.Badge("status"),
			).EmptyText("No monthly Stats are available yet."),
			page.Form("mark_paid", "Mark an invoice as paid", markInvoicePaid).
				With(
					field.BelongsTo("integration_id", "integrations").Required(),
					field.Text("month").Required().Max(7),
				).
				Submit("Mark as paid").
				Confirm("Mark this completed month's invoice as paid?"),
		)
}

func invoiceRows(r *web.Request) ([]map[string]any, error) {
	integrations, err := model.Query[models.Integration]().Get(r)
	if err != nil {
		return nil, err
	}
	if rawID := strings.TrimSpace(r.URL.Query().Get("integration_id")); rawID != "" {
		id, parseErr := strconv.ParseInt(rawID, 10, 64)
		if parseErr != nil || id <= 0 {
			return []map[string]any{}, nil
		}
		filtered := integrations[:0]
		for _, integration := range integrations {
			if integration.ID == id {
				filtered = append(filtered, integration)
			}
		}
		integrations = filtered
	}
	stats, err := db.Table("stats").Get[models.Stats](r)
	if err != nil {
		return nil, err
	}
	payments, err := db.Table("invoice_payments").Get[invoicePayment](r)
	if err != nil {
		return nil, err
	}

	paymentByMonth := make(map[string]bool, len(payments))
	for _, payment := range payments {
		if payment.PaidAt != nil {
			paymentByMonth[fmt.Sprintf("%d/%s", payment.IntegrationID, payment.Month)] = true
		}
	}

	integrationByID := make(map[int64]models.Integration, len(integrations))
	for _, integration := range integrations {
		integrationByID[integration.ID] = integration
	}

	monthly := make(map[string]*invoiceStat)
	for _, stat := range stats {
		if stat.IntegrationID == nil {
			continue
		}
		integration, ok := integrationByID[*stat.IntegrationID]
		if !ok {
			continue
		}
		prefix := "stats." + integration.Name + "."
		if !strings.HasPrefix(stat.Name, prefix) {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(stat.Name, prefix), ".")
		if len(parts) != 3 || parts[1] != "eur" {
			continue
		}
		if _, err := time.Parse("2006-01", parts[0]); err != nil {
			continue
		}
		key := fmt.Sprintf("%d/%s", integration.ID, parts[0])
		if monthly[key] == nil {
			monthly[key] = &invoiceStat{}
		}
		switch parts[2] {
		case "deposits":
			monthly[key].Deposits = stat.Value
		case "withdrawals":
			monthly[key].Withdrawals = stat.Value
		case "ggr":
			monthly[key].GGR = stat.Value
		case "hold":
			monthly[key].Hold = stat.Value
		}
	}

	currentMonth := time.Now().UTC().Format("2006-01")
	rows := make([]map[string]any, 0, len(monthly))
	for key, values := range monthly {
		parts := strings.SplitN(key, "/", 2)
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		integration := integrationByID[id]
		status := "Proforma"
		if parts[1] < currentMonth {
			status = "Unpaid"
		}
		if paymentByMonth[key] {
			status = "Paid"
		}
		rows = append(rows, map[string]any{
			"integration": integration.Name,
			"month": parts[1],
			"deposits": values.Deposits,
			"withdrawals": values.Withdrawals,
			"ggr": values.GGR,
			"hold": values.Hold,
			"status": status,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i]["month"] == rows[j]["month"] {
			return rows[i]["integration"].(string) < rows[j]["integration"].(string)
		}
		return rows[i]["month"].(string) > rows[j]["month"].(string)
	})
	return rows, nil
}

func markInvoicePaid(r *web.Request, in action.Input) (action.Result, error) {
	u := models.CurrentUser(r)
	if u == nil {
		return action.Result{}, auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "invoices.mark_paid")
	if err != nil {
		return action.Result{}, err
	}
	if !allowed {
		return action.Result{}, auth.Allow(false)
	}

	integrationID, err := strconv.ParseInt(in.Values.String("integration_id"), 10, 64)
	if err != nil || integrationID <= 0 {
		return action.Result{}, action.Invalid("integration_id", "Choose a valid integration.")
	}
	month := in.Values.String("month")
	monthStart, err := time.Parse("2006-01", month)
	if err != nil || monthStart.Format("2006-01") != month {
		return action.Result{}, action.Invalid("month", "Enter a month in YYYY-MM format.")
	}
	currentMonth := time.Now().UTC()
	currentMonth = time.Date(currentMonth.Year(), currentMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	if !monthStart.Before(currentMonth) {
		return action.Result{}, action.Invalid("month", "Only completed months can be marked as paid.")
	}

	integration, err := model.Query[models.Integration]().WhereEq("id", integrationID).First(r)
	if err != nil {
		return action.Result{}, err
	}
	statName := fmt.Sprintf("stats.%s.%s.eur.ggr", integration.Name, month)
	exists, err := db.Table("stats").WhereEq("integration_id", integrationID).WhereEq("name", statName).Exists(r)
	if err != nil {
		return action.Result{}, err
	}
	if !exists {
		return action.Result{}, action.Invalid("month", "No Stats exist for this integration and month.")
	}

	existing, err := db.Table("invoice_payments").
		WhereEq("integration_id", integrationID).
		WhereEq("month", month).
		Get[invoicePayment](r)
	if err != nil {
		return action.Result{}, err
	}
	if len(existing) > 0 && existing[0].PaidAt != nil {
		return action.Message("Invoice for %s (%s) is already paid.", integration.Name, month), nil
	}

	now := time.Now().UTC()
	_, err = db.Table("invoice_payments").UpsertSet(r,
		[]db.Values{{"integration_id": integrationID, "month": month, "paid_at": now, "created_at": now, "updated_at": now}},
		[]string{"integration_id", "month"},
		db.Values{"paid_at": db.Excluded("paid_at"), "updated_at": now},
	)
	if err != nil {
		return action.Result{}, err
	}
	return action.Message("Invoice for %s (%s) marked as paid.", integration.Name, month), nil
}
