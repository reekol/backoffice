package services

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// activatePrimaryAdmin ensures the account configured through ADMIN_EMAIL is
// never locked out by the user activation controls.
func activatePrimaryAdmin(ctx context.Context) {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	if email == "" {
		return
	}

	users, err := model.Query[models.User]().WhereEq("email", email).Limit(1).Get(ctx)
	if err != nil {
		log.Printf("Could not load primary admin %s: %v", email, err)
		return
	}
	if len(users) == 0 {
		log.Printf("Primary admin %s was not found; activation will be applied when the account exists", email)
		return
	}

	user := users[0]
	if user.Active && user.ActiveFrom == nil && user.ActiveTo == nil {
		return
	}

	if err := model.Update(ctx, &user, db.Values{
		"active":      true,
		"active_from": nil,
		"active_to":   nil,
		"updated_at":  time.Now().UTC(),
	}); err != nil {
		log.Printf("Could not activate primary admin %s: %v", email, fmt.Errorf("update account: %w", err))
		return
	}

	log.Printf("Primary admin %s has been activated", email)
}
