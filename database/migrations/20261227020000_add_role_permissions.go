package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addRolePermissions stores each role's resource-operation grants as JSON.
// Existing group_permissions rows remain in place for legacy permissions.
func addRolePermissions(ctx context.Context) error {
	return schema.Alter(ctx, "groups", func(table *schema.Blueprint) {
		table.Text("permissions").Default("[]")
	})
}
