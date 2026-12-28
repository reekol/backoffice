package gamecatalog

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"
	"sort"
	"strconv"
	"strings"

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


type frontendGame struct {
	Name                 string            `json:"name"`
	Stars                string            `json:"stars"`
	Tags                 []string          `json:"tags"`
	Description          string            `json:"descr"`
	Badge                string            `json:"badge"`
	Symbol               string            `json:"symbol"`
	Colors               map[string]string `json:"colors"`
	MarkerColorName      string            `json:"markerColorName"`
	MarkerColor          string            `json:"markerColor"`
	ID                   string            `json:"id"`
	LaunchURL            string            `json:"launch_url"`
	ThumbnailURL         string            `json:"thumbnail_url"`
	CatalogHref          string            `json:"catalog_href"`
	ConfigurationURL     string            `json:"configuration_url"`
	ConfigurationUIURL   string            `json:"configuration_ui_url"`
	BroadcastReceiverURL string            `json:"broadcast_receiver_url"`
	DefaultThumbnailURL  string            `json:"default_thumbnail_url"`
	RTP                  string            `json:"rtp,omitempty"`
	ConfigHeight         string            `json:"config_height,omitempty"`
	ConfigNumberOfReels  string            `json:"config_number_of_reels,omitempty"`
}

type frontendPageResult struct {
	Games      []game `json:"games"`
	Total      int    `json:"total"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	TotalPages int    `json:"total_pages"`
}

var defaultColors = map[string]string{
	"--c1": "#315b2a",
	"--c2": "#111d17",
	"--glow": "#a6e56b66",
}


// IndexFrontend returns the running games in the legacy casino catalog format.
func IndexFrontend(r *web.Request) *web.Response {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(query) > 120 {
		return frontendJSONError(http.StatusBadRequest, "search query is too long")
	}

	filter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("filter")))
	if filter == "" {
		filter = "all"
	}
	if filter != "all" && filter != "new" && filter != "favorites" {
		return frontendJSONError(http.StatusBadRequest, "invalid catalog filter")
	}

	favoriteNames := map[string]bool{}
	if raw := r.URL.Query().Get("favorite_names"); raw != "" {
		var names []string
		if len(raw) > 16000 || json.Unmarshal([]byte(raw), &names) != nil {
			return frontendJSONError(http.StatusBadRequest, "invalid favorite list")
		}
		for _, name := range names {
			if len(name) <= 200 {
				favoriteNames[strings.ToLower(name)] = true
			}
		}
	}

	page := frontendPositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := frontendPositiveInt(r.URL.Query().Get("page_size"), 9)
	if pageSize > 500 {
		pageSize = 500
	}

	records, err := model.Query[models.GameCatalog]().WhereEq("running", true).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	games := make([]frontendGame, 0, len(records))
	for _, record := range records {
		if query != "" && !strings.Contains(strings.ToLower(record.Name), strings.ToLower(query)) {
			continue
		}
		if filter == "favorites" && !favoriteNames[strings.ToLower(record.Name)] {
			continue
		}

		rtp := ""
		if record.RTP != 0 {
			rtp = strconv.FormatFloat(record.RTP, 'f', -1, 64)
		}
		games = append(games, frontendGame{
			Name: record.Name, Stars: "★★★★★", Tags: []string{"popular"},
			Description: record.Description, Badge: "", Symbol: "🎰",
			Colors: cloneFrontendDefaultColors(), MarkerColorName: "Amber", MarkerColor: "#ffc45e",
			ID: frontendPublicID(record.PublicID), LaunchURL: "", ThumbnailURL: record.Icon,
			CatalogHref: record.Href, ConfigurationURL: "",
			ConfigurationUIURL: record.ConfigurationUI,
			BroadcastReceiverURL: record.BroadcastReceiver,
			DefaultThumbnailURL: "/thumbnails/default.svg", RTP: rtp,
			ConfigHeight: frontendPositiveString(record.Height),
			ConfigNumberOfReels: frontendPositiveString(record.ReelsCount),
		})
	}

	sort.Slice(games, func(i, j int) bool { return games[i].Name < games[j].Name })

	if filter == "new" {
		filtered := games[:0]
		for _, entry := range games {
			for _, tag := range entry.Tags {
				if strings.EqualFold(tag, "new") {
					filtered = append(filtered, entry)
					break
				}
			}
		}
		games = filtered
	}

	if r.URL.Query().Get("shuffle") == "1" {
		if err := shuffleFrontendGames(games); err != nil {
			return web.Fail(err)
		}
		page = 1
	}

	total := len(games)
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	return web.JSON(frontendPageResult{
		Games: games[start:end], Total: total, Page: page,
		PageSize: pageSize, TotalPages: totalPages,
	})
}


func cloneFrontendDefaultColors() map[string]string {
	colors := make(map[string]string, len(defaultColors))
	for key, value := range defaultColors {
		colors[key] = value
	}
	return colors
}

func shuffleFrontendGames(games []frontendGame) error {
	for i := len(games) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}
		j := int(n.Int64())
		games[i], games[j] = games[j], games[i]
	}
	return nil
}

func frontendPublicID(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func frontendPositiveString(value int) string {
	if value < 1 {
		return ""
	}
	return strconv.Itoa(value)
}

func frontendPositiveInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func frontendJSONError(status int, message string) *web.Response {
	return web.Fail(&web.Error{Status: status, Message: message})
}
