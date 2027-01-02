package listeners

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/ulid"
)

type invoiceStatSnapshotItem struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// invoiceStatsSnapshot returns every Stats name/value pair belonging to the
// invoice's Integration and UTC billing month.
func invoiceStatsSnapshot(ctx context.Context, integrationID int64, month string) (string, error) {
	monthStart, err := time.ParseInLocation("2006-01", month, time.UTC)
	if err != nil {
		return "", err
	}
	monthEnd := monthStart.AddDate(0, 1, 0)

	stats, err := model.Query[models.Stats]().
		WhereEq("integration_id", integrationID).
		Get(ctx)
	if err != nil {
		return "", err
	}

	items := make([]invoiceStatSnapshotItem, 0, len(stats))
	for _, stat := range stats {
		statTime := stat.Time.UTC()
		if statTime.Before(monthStart) || !statTime.Before(monthEnd) {
			continue
		}
		items = append(items, invoiceStatSnapshotItem{Name: stat.Name, Value: stat.Value})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })

	encoded, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// refreshInvoiceStatsSnapshot updates an existing invoice without triggering
// another Invoice.Updated event.
func refreshInvoiceStatsSnapshot(ctx context.Context, integrationID int64, month string) error {
	invoices, err := model.Query[models.Invoice]().
		WhereEq("integration_id", integrationID).
		WhereEq("month", month).
		Limit(1).
		Get(ctx)
	if err != nil {
		return err
	}
	if len(invoices) == 0 {
		return nil
	}

	snapshot, err := invoiceStatsSnapshot(ctx, integrationID, month)
	if err != nil {
		return err
	}
	_, err = db.Table("invoices").WhereEq("id", invoices[0].ID).Update(ctx, db.Values{
		"stats_snapshot": snapshot,
	})
	return err
}

// ensureInvoiceForStats creates or updates the invoice for a Stats
// integration/month pair through the Invoice model lifecycle.
func ensureInvoiceForStats(ctx context.Context, stats models.Stats) error {
	if stats.IntegrationID == nil || *stats.IntegrationID <= 0 || stats.Time.IsZero() {
		return nil
	}

	statDate := stats.Time.UTC()
	month := time.Date(statDate.Year(), statDate.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")

	invoices, err := model.Query[models.Invoice]().
		WhereEq("integration_id", *stats.IntegrationID).
		WhereEq("month", month).
		Limit(1).
		Get(ctx)
	if err != nil {
		return err
	}

	if len(invoices) == 0 {
		id, err := ulid.New(statDate)
		if err != nil {
			return err
		}
		invoice := models.Invoice{
			ULID:          id,
			IntegrationID: *stats.IntegrationID,
			Month:         month,
			Status:        models.InvoiceStatusProForma,
			CreatedAt:     statDate,
			UpdatedAt:     statDate,
		}
		if err := model.Create(ctx, &invoice); err != nil {
			return err
		}
		invoices = []models.Invoice{invoice}
	} else {
		invoice := invoices[0]
		invoice.UpdatedAt = statDate
		if err := model.Save(ctx, &invoice); err != nil {
			return err
		}
	}

	// Link each Stats row to the invoice for its integration and billing month.
	_, err = db.Table("stats").WhereEq("id", stats.ID).Update(ctx, db.Values{
		"invoice_id": invoices[0].ID,
	})
	return err
}

// syncInvoiceIntegrationDetails refreshes the persisted Integration details
// and complete monthly Stats snapshot without recursively dispatching events.
func syncInvoiceIntegrationDetails(ctx context.Context, invoice models.Invoice, assignULID bool) error {
	integrations, err := model.Query[models.Integration]().
		WhereEq("id", invoice.IntegrationID).
		Limit(1).
		Get(ctx)
	if err != nil {
		return err
	}
	if len(integrations) != 1 {
		return nil
	}

	snapshot, err := invoiceStatsSnapshot(ctx, invoice.IntegrationID, invoice.Month)
	if err != nil {
		return err
	}

	integration := integrations[0]
	values := db.Values{
		"integration_name":       integration.Name,
		"integration_date_from": integration.DateFrom,
		"integration_date_to":   integration.DateTo,
		"integration_active":     integration.Active,
		"integration_hold_value": integration.Hold,
		"stats_snapshot":         snapshot,
	}

	if assignULID && invoice.ULID == "" {
		id, err := ulid.New(time.Now().UTC())
		if err != nil {
			return err
		}
		values["ulid"] = id
	}

	_, err = db.Table("invoices").WhereEq("id", invoice.ID).Update(ctx, values)
	return err
}

// OnInvoiceCreated assigns a ULID and captures Integration details and Stats.
func OnInvoiceCreated(ctx context.Context, event model.Created[models.Invoice]) error {
	return syncInvoiceIntegrationDetails(ctx, event.Model, true)
}

// OnInvoiceUpdated refreshes Integration details and Stats whenever an Invoice
// is updated. A direct table update avoids recursively dispatching this event.
func OnInvoiceUpdated(ctx context.Context, event model.Updated[models.Invoice]) error {
	return syncInvoiceIntegrationDetails(ctx, event.Model, false)
}
