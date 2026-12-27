package listeners_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"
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
	}
	if err := model.Create(client.Context(), &integration); err != nil {
		t.Fatal(err)
	}

	// A stale GGR value must be corrected from the source stats when the
	// next request event touches this integration/month.
	staleGGR := models.Stats{
		Name:  "stats.Example.2026-12.eur.ggr",
		Value: 0.131,
		Time:  time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
	}
	if err := model.Create(client.Context(), &staleGGR); err != nil {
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
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.ggr", 9.5)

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
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.deposits", 20)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.withdrawals", 1.25)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.ggr", 18.75)

	if err := listeners.OnRequestDelete(client.Context(), model.Deleted[models.Request]{Model: updated}); err != nil {
		t.Fatal(err)
	}
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.deposits", 0)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.withdrawals", 0)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.ggr", 0)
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
}

func assertStatValue(t *testing.T, ctx context.Context, name string, want float64) {
	t.Helper()
	rows, err := db.Table("stats").WhereEq("name", name).Get[models.Stats](ctx)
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
	rows, err := db.Table("stats").WhereEq("name", name).Get[models.Stats](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Errorf("expected no stat row for %q, got %d", name, len(rows))
	}
}
