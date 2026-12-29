package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addRequestEndpointID(ctx context.Context) error {
	if err := schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.ForeignID("endpoint_id").Nullable().References("endpoints").NullOnDelete()
	}); err != nil {
		return err
	}

	type requestRow struct {
		ID            int64  `db:"id"`
		EndpointCRC32 string `db:"endpoint_crc32"`
	}
	type endpointRow struct {
		ID int64 `db:"id"`
	}

	requests, err := db.Table("requests").Select("id", "endpoint_crc32").Get[requestRow](ctx)
	if err != nil {
		return err
	}

	for _, request := range requests {
		endpoints, err := db.Table("endpoints").
			Select("id").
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
			"endpoint_id": endpoints[0].ID,
		}); err != nil {
			return err
		}
	}

	return nil
}
