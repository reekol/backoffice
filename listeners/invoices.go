package listeners

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/ulid"
)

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
			CreatedAt:     statDate,
			UpdatedAt:     statDate,
		}
		return model.Create(ctx, &invoice)
	}

	invoice := invoices[0]
	invoice.UpdatedAt = statDate
	return model.Save(ctx, &invoice)
}

// syncInvoiceIntegrationDetails refreshes the persisted Integration details
// without calling model.Save, avoiding a recursive Invoice.Updated event.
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

	integration := integrations[0]
	values := db.Values{
		"integration_name":       integration.Name,
		"integration_date_from": integration.DateFrom,
		"integration_date_to":   integration.DateTo,
		"integration_active":     integration.Active,
		"integration_hold_value": integration.Hold,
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

// OnInvoiceCreated assigns a ULID and captures the current Integration details.
func OnInvoiceCreated(ctx context.Context, event model.Created[models.Invoice]) error {
	return syncInvoiceIntegrationDetails(ctx, event.Model, true)
}

// OnInvoiceUpdated refreshes the Integration details whenever an Invoice is
// updated. A direct table update avoids recursively dispatching this event.
func OnInvoiceUpdated(ctx context.Context, event model.Updated[models.Invoice]) error {
	return syncInvoiceIntegrationDetails(ctx, event.Model, false)
}
