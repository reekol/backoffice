// Package panel is the app's admin panel: its resources and who may use
// it. admin/cmd/install wrote it; it is yours to change.
package panel

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"

	"app/models"
)

// Configure sets up the panel: admin.New(panel.Configure) in
// bootstrap/app.go.
func Configure(c *admin.Config) {
	// Only signed-in users whose email is in ADMIN_EMAILS (.env,
	// comma-separated) may use the panel; with none listed it stays locked.
	// The email must be the same letter for letter: to a looser comparison
	// someone else's address can pass for yours.
	// Replace this with your own rule, a role say, once you have one.
	emails := c.AdminEmails
	c.CanAccess = func(r *web.Request) error {
		u := auth.User[models.User](r)
		return auth.Allow(u != nil && slices.Contains(emails, u.Email))
	}
	c.User = func(r *web.Request) admin.UserInfo {
		u := auth.User[models.User](r)
		if u == nil {
			return admin.UserInfo{}
		}
		return admin.UserInfo{Name: u.Name, Email: u.Email}
	}
	c.Resources = []admin.Resource{Users{}}
}
