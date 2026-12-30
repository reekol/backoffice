package access

import (
	"context"
	"encoding/json"
	"os"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"github.com/tungstengo/tungsten/admin/field"

	"app/models"
)

const AdministratorsSlug = "administrators"

// PermissionOptions defines the resource-operation grants available to roles.
func PermissionOptions() []field.Option {
	resources := []string{"users", "requests", "groups", "stats", "integrations", "endpoints", "game_catalog", "currencies", "settings", "invoices"}
	operations := []string{"view", "create", "update", "delete", "restore", "force_delete", "export", "import", "action"}
	labels := map[string]string{"users": "Users", "requests": "Requests", "groups": "Roles", "stats": "Stats", "integrations": "Integrations", "endpoints": "Endpoints", "game_catalog": "Game Catalog", "currencies": "Currencies", "settings": "Settings", "invoices": "Invoices"}
	options := []field.Option{{Value: "admin:access", Label: "Admin panel — Access"}}
	for _, resource := range resources {
		for _, operation := range operations {
			if resource == "requests" && operation == "create" {
				continue
			}
			if resource == "game_catalog" && operation != "view" {
				continue
			}
			if (resource == "invoices" && operation != "view" && operation != "action") {
				continue
			}
			if (resource == "currencies" || resource == "settings") && operation != "view" && operation != "create" && operation != "update" {
				continue
			}
			value := resource + ":" + operation
			options = append(options, field.Option{Value: value, Label: labels[resource] + " — " + strings.ReplaceAll(operation, "_", " ")})
		}
	}
	options = append(options, field.Option{Value: "currencies:fetch_rates", Label: "Currencies — Fetch exchange rates"})
	options = append(options, field.Option{Value: "invoices:mark_paid", Label: "Invoices — Mark as paid"})
	return options
}

// IsSuperAdmin reports whether a user is the single account configured through ADMIN_EMAIL.
func IsSuperAdmin(ctx context.Context, userID int64) (bool, error) {
	configuredEmail := strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))
	if configuredEmail == "" {
		return false, nil
	}

	users, err := model.Query[models.User]().WhereEq("id", userID).Limit(1).Get(ctx)
	if err != nil {
		return false, err
	}
	return len(users) > 0 && strings.EqualFold(strings.TrimSpace(users[0].Email), configuredEmail), nil
}

// IsAdministrator reports whether a user belongs to the protected Administrators role
// or is the configured Super Admin account.
func IsAdministrator(ctx context.Context, userID int64) (bool, error) {
	isSuperAdmin, err := IsSuperAdmin(ctx, userID)
	if err != nil || isSuperAdmin {
		return isSuperAdmin, err
	}

	groupIDs, err := db.Table("group_user").WhereEq("user_id", userID).Pluck[int64](ctx, "group_id")
	if err != nil || len(groupIDs) == 0 {
		return false, err
	}
	return db.Table("groups").WhereIn("id", groupIDs).WhereEq("slug", AdministratorsSlug).Exists(ctx)
}

// HasPermission grants access only through the protected Admin role or an
// explicitly assigned dynamic role. Legacy group_permissions are deliberately
// not consulted: they must not silently grant access outside the role matrix.
func HasPermission(ctx context.Context, userID int64, permission string) (bool, error) {
	isAdmin, err := IsAdministrator(ctx, userID)
	if err != nil || isAdmin {
		return isAdmin, err
	}

	groupIDs, err := db.Table("group_user").WhereEq("user_id", userID).Pluck[int64](ctx, "group_id")
	if err != nil || len(groupIDs) == 0 {
		return false, err
	}
	groups, err := db.Table("groups").WhereIn("id", groupIDs).Get[models.Group](ctx)
	if err != nil {
		return false, err
	}

	wanted := normalizePermission(permission)
	resource, operation, ok := splitPermission(wanted)
	for _, group := range groups {
		if group.Permissions == "" {
			continue
		}
		var grants []string
		if err := json.Unmarshal([]byte(group.Permissions), &grants); err != nil {
			return false, err
		}
		for _, raw := range grants {
			grant := normalizePermission(raw)
			if grant == wanted || grant == "*:*" {
				return true, nil
			}
			if ok && (grant == resource+":*" || grant == "*:"+operation) {
				return true, nil
			}
		}
	}
	return false, nil
}

func normalizePermission(permission string) string {
	return strings.ReplaceAll(strings.TrimSpace(permission), ".", ":")
}

func splitPermission(permission string) (string, string, bool) {
	parts := strings.SplitN(permission, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}
