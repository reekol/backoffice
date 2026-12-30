package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func fixCurrenciesUniqueKey(ctx context.Context) error {
	return schema.Alter(ctx, "currencies", func(table *schema.Blueprint) {
		table.DropUnique("currencies_alphabetic_code_unique")
		table.Unique("entity", "alphabetic_code", "numeric_code")
	})
}
