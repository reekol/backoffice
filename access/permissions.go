package access

import (
	"context"

	"go.laravel.com/db"
)

// HasPermission reports whether a user receives a permission through any group.
func HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	permissionExists, err := db.Table("permissions").WhereEq("name", permission).Exists(ctx)
	if err != nil || !permissionExists {
		return false, err
	}

	permissionID, err := db.Table("permissions").
		WhereEq("name", permission).
		Value[int64](ctx, "id")
	if err != nil {
		return false, err
	}

	groupIDs, err := db.Table("group_user").
		WhereEq("user_id", userID).
		Pluck[int64](ctx, "group_id")
	if err != nil || len(groupIDs) == 0 {
		return false, err
	}

	return db.Table("group_permissions").
		WhereIn("group_id", groupIDs).
		WhereEq("permission_id", permissionID).
		Exists(ctx)
}
