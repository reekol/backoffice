package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type ProvisionAdmin struct{}

func (*ProvisionAdmin) Name() string        { return "admin:provision" }
func (*ProvisionAdmin) Description() string { return "Create or authorize the administrator configured in the environment" }

func (*ProvisionAdmin) Run(ctx context.Context, c *console.Console) error {
	name := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	password := os.Getenv("ADMIN_PASSWORD")

	if name == "" && email == "" && password == "" {
		c.Line("Admin provisioning skipped: ADMIN_NAME, ADMIN_EMAIL and ADMIN_PASSWORD are not configured.")
		return nil
	}
	if name == "" || email == "" || password == "" {
		return errors.New("ADMIN_NAME, ADMIN_EMAIL and ADMIN_PASSWORD must all be set")
	}
	if !strings.Contains(email, "@") {
		return errors.New("ADMIN_EMAIL must be a valid email address")
	}
	if len(password) < 12 {
		return errors.New("ADMIN_PASSWORD must contain at least 12 characters")
	}

	users, err := model.Query[models.User]().WhereEq("email", email).Limit(1).Get(ctx)
	if err != nil {
		return fmt.Errorf("find administrator: %w", err)
	}

	var user models.User
	if len(users) == 0 {
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return fmt.Errorf("hash administrator password: %w", err)
		}
		user = models.User{Name: name, Email: email, Password: hashed}
		if err := model.Create(ctx, &user); err != nil {
			return fmt.Errorf("create administrator: %w", err)
		}
		c.Successf("Created administrator account %s.", email)
	} else {
		user = users[0]
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return fmt.Errorf("hash administrator password: %w", err)
		}
		if err := model.Update(ctx, &user, db.Values{
			"name":     name,
			"password": hashed,
		}); err != nil {
			return fmt.Errorf("update administrator credentials: %w", err)
		}
		c.Successf("Updated administrator credentials from environment for %s.", email)
	}

	now := time.Now().UTC()
	if _, err := db.Table("groups").Upsert(ctx,
		[]db.Values{{"name": "Administrators", "slug": "administrators", "description": "Full access to the admin panel", "created_at": now, "updated_at": now}},
		[]string{"slug"},
		[]string{"name", "description", "updated_at"},
	); err != nil {
		return fmt.Errorf("provision administrator group: %w", err)
	}

	groupID, err := db.Table("groups").WhereEq("slug", "administrators").Value[int64](ctx, "id")
	if err != nil {
		return fmt.Errorf("find administrator group: %w", err)
	}

	permissions := []string{
		"admin.access",
		"users.view",
		"users.create",
		"users.update",
		"users.delete",
		"groups.manage",
		"currencies.view",
		"permissions.manage",
	}
	for _, permission := range permissions {
		if _, err := db.Table("permissions").Upsert(ctx,
			[]db.Values{{"name": permission, "created_at": now, "updated_at": now}},
			[]string{"name"},
			[]string{"updated_at"},
		); err != nil {
			return fmt.Errorf("provision permission %s: %w", permission, err)
		}

		permissionID, err := db.Table("permissions").WhereEq("name", permission).Value[int64](ctx, "id")
		if err != nil {
			return fmt.Errorf("find permission %s: %w", permission, err)
		}

		if _, err := db.Table("group_permissions").Upsert(ctx,
			[]db.Values{{"group_id": groupID, "permission_id": permissionID}},
			[]string{"group_id", "permission_id"},
			nil,
		); err != nil {
			return fmt.Errorf("assign permission %s: %w", permission, err)
		}
	}

	if _, err := db.Table("group_user").Upsert(ctx,
		[]db.Values{{"group_id": groupID, "user_id": user.ID}},
		[]string{"group_id", "user_id"},
		nil,
	); err != nil {
		return fmt.Errorf("assign administrator group: %w", err)
	}

	c.Successf("Administrator %s is assigned to the Administrators group.", email)
	return nil
}
