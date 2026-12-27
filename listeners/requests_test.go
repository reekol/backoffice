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

	// The create observer marks this request as accounted for in the database.
	request.StatsAccounted = true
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
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.deposits", 20)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.withdrawals", 1.25)

	if err := listeners.OnRequestDelete(client.Context(), model.Deleted[models.Request]{Model: updated}); err != nil {
		t.Fatal(err)
	}
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.deposits", 0)
	assertStatValue(t, client.Context(), "stats.Example.2027-01.eur.withdrawals", 0)
}


func TestLegacyRequestDoesNotReverseUntrackedStats(t *testing.T) {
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
	legacy := models.Request{
		IntegrationID: &integrationID,
		JSON:          `{"status":1,"deposit_eur":5,"withdraw_eur":2}`,
		Timestamp:     now,
	}
	updated := legacy
	updated.JSON = `{"status":1,"deposit_eur":8,"withdraw_eur":3}`
	if err := listeners.OnRequestUpdate(client.Context(), model.Updated[models.Request]{
		Model: updated,
		Changes: []model.Change{
			{Column: "json", Old: legacy.JSON, New: updated.JSON},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// The old amount was never counted, so only the updated amount is added.
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.deposits", 8)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.withdrawals", 3)

	// A legacy request deleted before being tracked must not subtract anything.
	if err := listeners.OnRequestDelete(client.Context(), model.Deleted[models.Request]{Model: legacy}); err != nil {
		t.Fatal(err)
	}
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.deposits", 8)
	assertStatValue(t, client.Context(), "stats.Example.2026-12.eur.withdrawals", 3)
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
