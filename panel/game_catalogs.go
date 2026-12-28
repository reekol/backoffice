package panel

import (
	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// GameCatalogs exposes the live Docker label snapshot as a read-only resource.
type GameCatalogs struct{ admin.Base[models.GameCatalog] }

func (GameCatalogs) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "game-catalog",
		Label:       "Game Catalog",
		Singular:    "game",
		Icon:        "gamepad-2",
		Group:       "Configuration",
		DefaultSort: "name",
		Search:      []string{"name", "public_id", "container_id", "href", "integ_url_demo"},
	}
}

func (GameCatalogs) Table() []column.Column {
	return []column.Column{
		column.Text("name").Sortable().Searchable(),
		column.Text("public_id").Searchable(),
		column.Text("container_id").Searchable(),
		column.Text("group"),
		column.Text("state").Sortable(),
		column.Text("height"),
		column.Text("reels_count"),
		column.Text("mode"),
		column.Text("rtp"),
		column.Boolean("running"),
		column.Date("last_seen_at").Sortable(),
	}
}

func (GameCatalogs) Detail() []column.Column {
	return []column.Column{
		column.Text("name"),
		column.Text("public_id"),
		column.Text("container_id"),
		column.Text("group"),
		column.Text("description"),
		column.Text("icon"),
		column.Text("href"),
		column.Text("integ_url_demo"),
		column.Text("configuration"),
		column.Text("height"),
		column.Text("reels_count"),
		column.Text("mode"),
		column.Text("rtp"),
		column.Text("configuration_ui"),
		column.Text("broadcast_receiver"),
		column.Text("state"),
		column.Boolean("running"),
		column.Text("labels"),
		column.Date("last_seen_at"),
	}
}

func (GameCatalogs) Can(r *web.Request, op admin.Op, _ *models.GameCatalog) error {
	user := models.CurrentUser(r)
	if user == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, user.ID, "game_catalog."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
