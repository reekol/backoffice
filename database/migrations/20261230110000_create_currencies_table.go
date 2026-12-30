package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCurrenciesTable(ctx context.Context) error {
	return schema.Create(ctx, "currencies", func(table *schema.Blueprint) {
		table.ID()
		table.String("entity")
		table.String("name")
		table.String("alphabetic_code")
		table.Unique("alphabetic_code")
		table.String("numeric_code")
		table.String("minor_unit")
		table.Timestamps()
	})
}
