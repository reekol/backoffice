package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/ulid"
)

func addInvoiceULID(ctx context.Context) error {
	if err := schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.String("ulid").Nullable()
	}); err != nil {
		return err
	}

	type invoiceRow struct {
		ID int64 `db:"id"`
	}
	invoices, err := db.Table("invoices").Select("id").Get[invoiceRow](ctx)
	if err != nil {
		return err
	}
	for _, invoice := range invoices {
		id, err := ulid.New(time.Now().UTC())
		if err != nil {
			return err
		}
		if _, err := db.Table("invoices").WhereEq("id", invoice.ID).Update(ctx, db.Values{
			"ulid": id,
		}); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.Unique("ulid")
	})
}
