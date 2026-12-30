package migrations

import (
	"context"
	"fmt"
	"strings"
	"time"

	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createInvoicePaymentsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "invoice_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("integration_id").Constrained().CascadeOnDelete()
		table.String("month")
		table.String("status").Default("Proforma")
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
		table.Unique("integration_id", "month")
	}); err != nil {
		return err
	}

	// Backfill invoice identities for monthly GGR Stats that already exist.
	// Subsequent identities are created by the request Stats listener.
	integrations, err := db.Table("integrations").Get[models.Integration](ctx)
	if err != nil {
		return err
	}
	stats, err := db.Table("stats").Get[models.Stats](ctx)
	if err != nil {
		return err
	}

	integrationNames := make(map[int64]string, len(integrations))
	for _, integration := range integrations {
		integrationNames[integration.ID] = integration.Name
	}
	currentMonth := time.Now().UTC().Format("2006-01")
	created := make(map[string]struct{})
	now := time.Now().UTC()

	for _, stat := range stats {
		if stat.IntegrationID == nil {
			continue
		}
		integrationName, ok := integrationNames[*stat.IntegrationID]
		if !ok {
			continue
		}
		prefix := "stats." + integrationName + "."
		if !strings.HasPrefix(stat.Name, prefix) {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(stat.Name, prefix), ".")
		if len(parts) != 3 || parts[1] != "eur" || parts[2] != "ggr" {
			continue
		}
		if _, err := time.Parse("2006-01", parts[0]); err != nil {
			continue
		}

		key := fmt.Sprintf("%d/%s", *stat.IntegrationID, parts[0])
		if _, exists := created[key]; exists {
			continue
		}
		created[key] = struct{}{}

		status := "Proforma"
		if parts[0] < currentMonth {
			status = "Unpaid"
		}
		if _, err := db.Table("invoice_payments").Insert(ctx, db.Values{
			"integration_id": *stat.IntegrationID,
			"month":           parts[0],
			"status":          status,
			"created_at":      now,
			"updated_at":      now,
		}); err != nil {
			return fmt.Errorf("backfill invoice identity for integration %d and month %s: %w", *stat.IntegrationID, parts[0], err)
		}
	}

	return nil
}
