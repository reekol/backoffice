package access

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"
	"github.com/tungstengo/tungsten/admin/field"

	"app/models"
)

const AdministratorsSlug = "administrators"

// PermissionOptions is the resource-operation matrix exposed in role forms.
func PermissionOptions() []field.Option {
	resources := []string{"users", "requests", "groups"}
	operations := []string{"view", "create", "update", "delete", "restore", "force_delete", "export", "import", "action"}
	labels := map[string]string{
		"users": "Users", "requests": "Requests", "groups": "Roles",
	}
	var options []field.Option
	options = append(options, field.Option{Value: "admin:access", Label: "Admin panel — Access"})
	for _, resource := range resources {
		for _, operation := range operations {
			if resource == "requests" && operation == "create" { continue }
			value := resource + ":" + operation
			options = append(options, field.Option{Value: value, Label: labels[resource] + " — " + operation})
		}
	}
	return options
}

// IsAdministrator reports whether a user belongs to the protected Admin role.
func IsAdministrator(ctx context.Context, userID int64) (bool, error) {
	groupIDs, err := db.Table("group_user").WhereEq("user_id", userID).Pluck[int64](ctx, "group_id")
	if err != nil || len(groupIDs) == 0 { return false, err }
	return db.Table("groups").WhereIn("id", groupIDs).WhereEq("slug", AdministratorsSlug).Exists(ctx)
}

// HasPermission combines legacy named permissions with the new per-role grants.
func HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	admin, err := IsAdministrator(ctx, userID)
	if err != nil || admin { return admin, err }

	// Keep compatibility with existing named permissions during migration.
	if exists, err := legacyPermission(ctx, userID, permission); err != nil || exists {
		return exists, err
	}

	groupIDs, err := db.Table("group_user").WhereEq("user_id", userID).Pluck[int64](ctx, "group_id")
	if err != nil || len(groupIDs) == 0 { return false, err }
	groups, err := db.Table("groups").WhereIn("id", groupIDs).Get[models.Group](ctx)
	if err != nil { return false, err }

	for _, group := range groups {
		var grants []string
		if group.Permissions == "" { continue }
		if err := json.Unmarshal([]byte(group.Permissions), &grants); err != nil { return false, err }
		for _, grant := range grants {
			if grant == permission { return true, nil }
			resource, operation, ok := splitPermission(permission)
			if ok && (grant == resource+":*" || grant == "*:"+operation || grant == "*:*") { return true, nil }
		}
	}
	return false, nil
}

func splitPermission(permission string) (string, string, bool) {
	for i, r := range permission {
		if r == '.' || r == ':' {
			return permission[:i], permission[i+1:], true
		}
	}
	return "", "", false
}

func legacyPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	exists, err := db.Table("permissions").WhereEq("name", permission).Exists(ctx)
	if err != nil || !exists { return false, err }
	id, err := db.Table("permissions").WhereEq("name", permission).Value[int64](ctx, "id")
	if err != nil { return false, err }
	groupIDs, err := db.Table("group_user").WhereEq("user_id", userID).Pluck[int64](ctx, "group_id")
	if err != nil || len(groupIDs) == 0 { return false, err }
	return db.Table("group_permissions").WhereIn("group_id", groupIDs).WhereEq("permission_id", id).Exists(ctx)
}
