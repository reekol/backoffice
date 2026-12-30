package listeners_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/listeners"
	"app/models"
	"app/tests"
)

func TestRequestStatsFollowRequestLifecycle(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, time.December, 15, 12, 0, 0, 0, time.UTC)
	integration := models.Integration{
		Name:     "Example",
		Secret:   "secret",
		DateFrom: now.AddDate(0, -1, 0),
		DateTo:   now.AddDate(1, 0, 0),
		Active:   true,
		Hold:     20,
	}
	if err := model.Create(client.Context(), &integration); err != nil {
		t.Fatal(err)
	}

	integrationID := integration.ID
	request := models.Request{
		IntegrationID: &integrationID,
		JSON:          `{"status":1,"deposit_eur":12.5,"withdraw_eur":3}`,
		Timestamp:     now,
	}
	if err := listeners.OnRequestCreate(client.Context(), model.Created[models.Request]{Model: request}); err != nil {
		t.Fatal(err)
	}

	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.deposits", 12.5)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.withdrawals", 3)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.ggr", -9.5)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.hold", -1.9)
	assertInvoiceExists(t, client.Context(), integrationID, "2026-12")
	assertInvoiceIntegrationStats(t, client.Context(), integrationID, "2026-12", 4)

	updated := request
	updated.JSON = `{"status":1,"deposit_eur":20,"withdraw_eur":1.25}`
	updated.Timestamp = now.AddDate(0, 1, 0)
	if err := listeners.OnRequestUpdate(client.Context(), model.Updated[models.Request]{
		Model: updated,
		Changes: []model.Change{
			{Column: "json", Old: request.JSON, New: updated.JSON},
			{Column: "timestamp", Old: request.Timestamp, New: updated.Timestamp},
		},
	}); err != nil {
		t.Fatal(err)
	}

	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.deposits", 0)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.withdrawals", 0)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.ggr", 0)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.hold", 0)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.deposits", 20)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.withdrawals", 1.25)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.ggr", -18.75)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.hold", -3.75)
	assertInvoiceExists(t, client.Context(), integrationID, "2027-01")
	assertInvoiceIntegrationStats(t, client.Context(), integrationID, "2026-12", 4)
	assertInvoiceIntegrationStats(t, client.Context(), integrationID, "2027-01", 4)

	if err := listeners.OnRequestDelete(client.Context(), model.Deleted[models.Request]{Model: updated}); err != nil {
		t.Fatal(err)
	}
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.deposits", 0)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.withdrawals", 0)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.ggr", 0)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.hold", 0)
}

func TestRequestStatsRequireNumericStatusOne(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, time.December, 15, 12, 0, 0, 0, time.UTC)
	integration := models.Integration{
		Name:     "Example",
		Secret:   "secret",
		DateFrom: now.AddDate(0, -1, 0),
		DateTo:   now.AddDate(1, 0, 0),
		Active:   true,
	}
	if err := model.Create(client.Context(), &integration); err != nil {
		t.Fatal(err)
	}

	integrationID := integration.ID
	request := models.Request{
		IntegrationID: &integrationID,
		JSON:          `{"status":"1","deposit_eur":99,"withdraw_eur":50}`,
		Timestamp:     now,
	}
	if err := listeners.OnRequestCreate(client.Context(), model.Created[models.Request]{Model: request}); err != nil {
		t.Fatal(err)
	}

	assertStatMissing(t, client.Context(), "stats.Example.2026-12.eur.deposits")
	assertStatMissing(t, client.Context(), "stats.Example.2026-12.eur.withdrawals")
	assertStatMissing(t, client.Context(), "stats.Example.2026-12.eur.ggr")
	assertInvoiceMissing(t, client.Context(), integrationID, "2026-12")
}

func TestStatsUpdateCreatesMissingInvoice(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, time.December, 15, 12, 0, 0, 0, time.UTC)
	integration := models.Integration{
		Name:     "Example",
		Secret:   "secret",
		DateFrom: now.AddDate(0, -1, 0),
		DateTo:   now.AddDate(1, 0, 0),
		Active:   true,
	}
	if err := model.Create(client.Context(), &integration); err != nil {
		t.Fatal(err)
	}

	integrationID := integration.ID
	stat := models.Stats{
		Name:          "stats.Example.2026-12.eur.deposits",
		Value:         10,
		Time:          now,
		IntegrationID: &integrationID,
	}
	if err := model.Create(client.Context(), &stat); err != nil {
		t.Fatal(err)
	}
	assertInvoiceExists(t, client.Context(), integrationID, "2026-12")
	assertInvoiceIntegrationStats(t, client.Context(), integrationID, "2026-12", 1)

	invoices, err := model.Query[models.Invoice]().
		WhereEq("integration_id", integrationID).
		WhereEq("month", "2026-12").
		Limit(1).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Delete(client.Context(), &invoices[0]); err != nil {
		t.Fatal(err)
	}

	stat.Value = 11
	if err := model.Save(client.Context(), &stat); err != nil {
		t.Fatal(err)
	}
	assertInvoiceExists(t, client.Context(), integrationID, "2026-12")
	assertInvoiceIntegrationStats(t, client.Context(), integrationID, "2026-12", 1)
}

func assertStatValue(t *testing.T, ctx context.Context, name string, want float64) {
	t.Helper()
	rows, err := model.Query[models.Stats]().WhereEq("name", name).Limit(1).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one stat row for %q, got %d", name, len(rows))
	}
	if rows[0].Value != want {
		t.Errorf("stat %q = %v, want %v", name, rows[0].Value, want)
	}
}

func assertStatMissing(t *testing.T, ctx context.Context, name string) {
	t.Helper()
	rows, err := model.Query[models.Stats]().WhereEq("name", name).Limit(1).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Errorf("expected no stat row for %q, got %d", name, len(rows))
	}
}

func assertInvoiceExists(t *testing.T, ctx context.Context, integrationID int64, month string) {
	t.Helper()
	rows, err := model.Query[models.Invoice]().
		WhereEq("integration_id", integrationID).
		WhereEq("month", month).
		Limit(1).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected invoice for integration %d in %s, got %d", integrationID, month, len(rows))
	}
}

func assertInvoiceIntegrationStats(t *testing.T, ctx context.Context, integrationID int64, month string, want int) {
	t.Helper()
	invoices, err := model.Query[models.Invoice]().
		With("integration", "integration.stats").
		WhereEq("integration_id", integrationID).
		WhereEq("month", month).
		Limit(1).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(invoices) != 1 {
		t.Fatalf("expected invoice for integration %d in %s, got %d", integrationID, month, len(invoices))
	}
	if invoices[0].Integration == nil {
		t.Fatalf("invoice %s did not eager-load its integration", month)
	}
	count := 0
	for _, stat := range invoices[0].Integration.Stats {
		if stat.Time.UTC().Format("2006-01") == month {
			count++
		}
	}
	if count != want {
		t.Errorf("invoice %s integration has %d Stats rows for the month, want %d", month, count, want)
	}
}

func assertInvoiceMissing(t *testing.T, ctx context.Context, integrationID int64, month string) {
	t.Helper()
	rows, err := model.Query[models.Invoice]().
		WhereEq("integration_id", integrationID).
		WhereEq("month", month).
		Limit(1).
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Errorf("expected no invoice for integration %d in %s, got %d", integrationID, month, len(rows))
	}
}
