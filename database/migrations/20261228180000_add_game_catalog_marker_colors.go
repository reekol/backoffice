package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGameCatalogMarkerColors(ctx context.Context) error {
	return schema.Alter(ctx, "game_catalog", func(table *schema.Blueprint) {
		table.String("marker_color_name").Default("")
		table.String("marker_color").Default("")
	})
}
