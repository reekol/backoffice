package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSettingSecret(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.Boolean("secret").Default(false)
	})
}
