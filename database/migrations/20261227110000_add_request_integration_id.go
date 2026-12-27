package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addRequestIntegrationID(ctx context.Context) error {
	if err := schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.ForeignID("integration_id").Nullable().References("integrations").NullOnDelete()
	}); err != nil {
		return err
	}

	type requestRow struct {
		ID            int64  `db:"id"`
		EndpointCRC32 string `db:"endpoint_crc32"`
	}
	type endpointRow struct {
		IntegrationID int64 `db:"integration_id"`
	}

	requests, err := db.Table("requests").Select("id", "endpoint_crc32").Get[requestRow](ctx)
	if err != nil {
		return err
	}

	for _, request := range requests {
		endpoints, err := db.Table("endpoints").
			Select("integration_id").
			WhereEq("crc32", request.EndpointCRC32).
			Limit(1).
			Get[endpointRow](ctx)
		if err != nil {
			return err
		}
		if len(endpoints) == 0 {
			continue
		}
		if _, err := db.Table("requests").WhereEq("id", request.ID).Update(ctx, db.Values{
			"integration_id": endpoints[0].IntegrationID,
		}); err != nil {
			return err
		}
	}

	return nil
}
