package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSettingIsSecret(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.Boolean("is_secret").Default(false)
	})
}
