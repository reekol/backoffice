package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func dropSettingSecret(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.DropColumn("secret")
	})
}
