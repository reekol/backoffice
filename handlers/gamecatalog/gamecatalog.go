package gamecatalog

import (
	"sort"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// item is the public representation of a discovered game.
// Internal container identifiers, raw Docker labels, and the private configuration
// fetch URL are intentionally kept out of the frontend response.
type item struct {
	PublicID string `json:"public_id"`
	Name        string  `json:"name"`
	Group       string  `json:"group"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
	Href        string  `json:"href"`
	IntegURLDemo       string  `json:"integ_url_demo"`
	ConfigurationUI   string  `json:"configuration_ui_url"`
	BroadcastReceiver string  `json:"broadcast_receiver_url"`
	Height      int     `json:"height"`
	ReelsCount  int     `json:"reels_count"`
	Mode        string  `json:"mode"`
	RTP         float64 `json:"rtp"`
}

func gameCatalogPublicID(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// Index returns the currently running games from the GameCatalog model.
func Index(r *web.Request) *web.Response {
	games, err := model.Query[models.GameCatalog]().WhereEq("running", true).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	data := make([]item, 0, len(games))
	for _, game := range games {
		data = append(data, item{
			PublicID: gameCatalogPublicID(game.PublicID),
			Name: game.Name,
			Group: game.Group,
			Description: game.Description,
			Icon: game.Icon,
			Href: game.Href,
			IntegURLDemo: game.IntegURLDemo,
			ConfigurationUI: game.ConfigurationUI,
			BroadcastReceiver: game.BroadcastReceiver,
			Height: game.Height,
			ReelsCount: game.ReelsCount,
			Mode: game.Mode,
			RTP: game.RTP,
		})
	}
	sort.Slice(data, func(i, j int) bool {
		return data[i].Name < data[j].Name
	})

	return web.JSON(data)
}
