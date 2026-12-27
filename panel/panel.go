// Package panel configures the application's Tungsten admin panel.
package panel

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/page"
	"github.com/tungstengo/tungsten/admin/widget"

	"app/access"
	"app/models"
)

func Configure(c *admin.Config) {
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

	c.Scripts = []string{"/js/admin.js"}
	c.ActivityLog = true
	c.Pages = []page.Page{
		page.New("requests-calendar", "Requests Calendar").
			Icon("calendar").
			Group("Monitoring").
			Blocks(page.Widgets(widget.Custom("Requests", "requests-calendar", requestsCalendarData))),
	}
	c.Resources = []admin.Resource{Users{}, Groups{}, Requests{}, Stats{}, Integrations{}, Endpoints{}}
}
