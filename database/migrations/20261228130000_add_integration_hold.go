package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIntegrationHold(ctx context.Context) error {
	return schema.Alter(ctx, "integrations", func(table *schema.Blueprint) {
		table.Float("hold").Default(0)
	})
}
