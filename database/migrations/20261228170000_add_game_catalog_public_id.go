package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGameCatalogPublicID(ctx context.Context) error {
	return schema.Alter(ctx, "game_catalog", func(table *schema.Blueprint) {
		table.String("public_id").Nullable()
		table.Unique("public_id")
	})
}
