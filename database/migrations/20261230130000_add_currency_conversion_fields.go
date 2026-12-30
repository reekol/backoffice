package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCurrencyConversionFields(ctx context.Context) error {
	return schema.Alter(ctx, "currencies", func(table *schema.Blueprint) {
		table.Double("conversion_ratio").Nullable()
		table.String("conversion_base").Nullable()
		table.Timestamp("conversion_time").Nullable()
	})
}
