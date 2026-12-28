package liveupdates

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/access"
	"app/models"
	"app/realtime"
)

func Events(r *web.Request) *web.Response {
	user := auth.User[models.User](r)
	if user == nil {
		return web.Abort(403)
	}
	allowed, err := access.HasPermission(r, user.ID, "admin.access")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(403)
	}

	changes, unsubscribe := realtime.Subscribe()
	return web.StreamEvents(func(send func(web.Event) error) error {
		defer unsubscribe()
		for {
			select {
			case <-r.Done():
				return nil
			case change, ok := <-changes:
				if !ok {
					return nil
				}
				if err := send(web.Event{Name: "model-changed", Data: change}); err != nil {
					return err
				}
			}
		}
	})
}
