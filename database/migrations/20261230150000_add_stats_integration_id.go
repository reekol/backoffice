package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addStatsIntegrationID(ctx context.Context) error {
	if err := schema.Alter(ctx, "stats", func(table *schema.Blueprint) {
		table.ForeignID("integration_id").Nullable().References("integrations").NullOnDelete()
	}); err != nil {
		return err
	}

	type integrationRow struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}
	type statRow struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}

	integrations, err := db.Table("integrations").Select("id", "name").Get[integrationRow](ctx)
	if err != nil {
		return err
	}
	stats, err := db.Table("stats").Select("id", "name").Get[statRow](ctx)
	if err != nil {
		return err
	}

	for _, stat := range stats {
		for _, integration := range integrations {
			if !strings.HasPrefix(stat.Name, "stats."+integration.Name+".") {
				continue
			}
			if _, err := db.Table("stats").WhereEq("id", stat.ID).Update(ctx, db.Values{
				"integration_id": integration.ID,
			}); err != nil {
				return err
			}
			break
		}
	}

	return nil
}
