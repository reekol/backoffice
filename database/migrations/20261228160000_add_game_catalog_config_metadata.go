package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGameCatalogConfigMetadata(ctx context.Context) error {
	return schema.Table(ctx, "game_catalog", func(table *schema.Blueprint) {
		table.Integer("height").Default(0)
		table.Integer("reels_count").Default(0)
		table.String("mode").Default("")
		table.Float("rtp").Default(0)
	})
}
