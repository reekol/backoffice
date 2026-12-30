// Package panel configures the application's Tungsten admin panel.
package panel

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/page"

	"app/access"
	"app/models"
)

func Configure(c *admin.Config) {
	c.Theme = "neon"
	c.Themes = []admin.Theme{
		{Name: "dark", Label: "Dark", Description: "A restrained charcoal interface.", Stylesheet: "/css/admin-themes.css"},
		{Name: "light", Label: "Light", Description: "A clean, warm light interface.", Stylesheet: "/css/admin-themes.css"},
		{Name: "neon", Label: "Neon", Description: "A vivid purple interface with electric cyan and magenta accents.", Stylesheet: "/css/admin-themes.css"},
		{Name: "clear", Label: "Clear", Description: "A translucent glass-inspired interface.", Stylesheet: "/css/admin-themes.css"},
		{Name: "granite", Label: "Granite", Description: "A cool, understated graphite interface.", Stylesheet: "/css/admin-themes.css"},
		{Name: "sunset", Label: "Sunset", Description: "A warm plum interface with coral accents.", Stylesheet: "/css/admin-themes.css"},
		{Name: "waterfall", Label: "Waterfall", Description: "A deep blue interface with icy aqua accents.", Stylesheet: "/css/admin-themes.css"},
	}
	c.CanAccess = func(r *web.Request) error {
		u := auth.User[models.User](r)
		if u == nil {
			return auth.Allow(false)
		}

		allowed, err := access.HasPermission(r, u.ID, "admin.access")
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}

	c.User = func(r *web.Request) admin.UserInfo {
		u := auth.User[models.User](r)
		if u == nil {
			return admin.UserInfo{}
		}
		return admin.UserInfo{Name: u.Name, Email: u.Email}
	}

	c.Scripts = []string{"/js/admin.js", "/js/users-activity.js"}
	c.ActivityLog = true
	c.Resources = []admin.Resource{Users{}, Groups{}, Requests{}, Stats{}, Integrations{}, Invoices{}, Endpoints{}, GameCatalogs{}, Currencies{}, Settings{}}
	c.Pages = []page.Page{monthlyInvoicesPage()}
}
