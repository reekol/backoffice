package migrations

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

type invoiceStatsSnapshotItem struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

func addInvoiceStatsSnapshot(ctx context.Context) error {
	if err := schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.Text("stats_snapshot").Default("[]")
	}); err != nil {
		return err
	}

	invoices, err := model.Query[models.Invoice]().Get(ctx)
	if err != nil {
		return err
	}
	for _, invoice := range invoices {
		monthStart, err := time.ParseInLocation("2006-01", invoice.Month, time.UTC)
		if err != nil {
			return err
		}
		monthEnd := monthStart.AddDate(0, 1, 0)
		stats, err := model.Query[models.Stats]().
			WhereEq("integration_id", invoice.IntegrationID).
			Get(ctx)
		if err != nil {
			return err
		}

		items := make([]invoiceStatsSnapshotItem, 0, len(stats))
		for _, stat := range stats {
			statTime := stat.Time.UTC()
			if statTime.Before(monthStart) || !statTime.Before(monthEnd) {
				continue
			}
			items = append(items, invoiceStatsSnapshotItem{Name: stat.Name, Value: stat.Value})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		encoded, err := json.Marshal(items)
		if err != nil {
			return err
		}
		if _, err := db.Table("invoices").WhereEq("id", invoice.ID).Update(ctx, db.Values{
			"stats_snapshot": string(encoded),
		}); err != nil {
			return err
		}
	}

	return nil
}
