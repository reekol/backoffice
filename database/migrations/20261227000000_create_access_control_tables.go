package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccessControlTables(ctx context.Context) error {
	if err := schema.Create(ctx, "groups", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Text("description").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "group_user", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Unique("group_id", "user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "group_permissions", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Unique("group_id", "permission_id")
	})
}
