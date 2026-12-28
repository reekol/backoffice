package gamecatalog

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// item is the public representation of a discovered game.
// Internal container identifiers, raw Docker labels, and the private configuration
// fetch URL are intentionally kept out of the response.
type item struct {
	PublicID          string  `json:"public_id"`
	Name              string  `json:"name"`
	Group             string  `json:"group"`
	Description       string  `json:"description"`
	Icon              string  `json:"icon"`
	Href              string  `json:"href"`
	IntegURLDemo      string  `json:"integ_url_demo"`
	ConfigurationUI   string  `json:"configuration_ui_url"`
	BroadcastReceiver string  `json:"broadcast_receiver_url"`
	Height            int     `json:"height"`
	ReelsCount        int     `json:"reels_count"`
	Mode              string  `json:"mode"`
	RTP               float64 `json:"rtp"`
	MarkerColorName   string  `json:"marker_color_name"`
	MarkerColor       string  `json:"marker_color"`
	Running           bool    `json:"running"`
}

type frontendItem struct {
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

type frontendPage struct {
	Games      []frontendItem `json:"games"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

var frontendColors = map[string]string{
	"--c1":   "#315b2a",
	"--c2":   "#111d17",
	"--glow": "#a6e56b66",
}

func gameCatalogPublicID(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func gameCatalogLaunchURL(publicID string) string {
	if publicID == "" {
		return ""
	}
	return "/g:" + publicID
}

// indexItems is the shared data source for both catalog response formats.
func indexItems(r *web.Request) ([]item, error) {
	games, err := model.Query[models.GameCatalog]().Get(r)
	if err != nil {
		return nil, err
	}

	data := make([]item, 0, len(games))
	for _, game := range games {
		data = append(data, item{
			PublicID:          gameCatalogPublicID(game.PublicID),
			Name:              game.Name,
			Group:             game.Group,
			Description:       game.Description,
			Icon:              game.Icon,
			Href:              game.Href,
			IntegURLDemo:      game.IntegURLDemo,
			ConfigurationUI:   game.ConfigurationUI,
			BroadcastReceiver: game.BroadcastReceiver,
			Height:            game.Height,
			ReelsCount:        game.ReelsCount,
			Mode:              game.Mode,
			RTP:               game.RTP,
			MarkerColorName:   game.MarkerColorName,
			MarkerColor:       game.MarkerColor,
			Running:           game.Running,
		})
	}

	sort.Slice(data, func(i, j int) bool {
		return data[i].Name < data[j].Name
	})

	return data, nil
}

// Index returns the currently running games in the GameCatalog format.
func Index(r *web.Request) *web.Response {
	games, err := indexItems(r)
	if err != nil {
		return web.Fail(err)
	}

	running := make([]item, 0, len(games))
	for _, game := range games {
		if game.Running {
			running = append(running, game)
		}
	}
	return web.JSON(running)
}

// FrontendGame renders the public game launch page.
func FrontendGame(r *web.Request) *web.Response {
	const publicGamePrefix = "/g:"
	if !strings.HasPrefix(r.URL.Path, publicGamePrefix) {
		return frontendError(http.StatusNotFound, "game not found")
	}
	publicID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, publicGamePrefix))
	if publicID == "" || strings.Contains(publicID, "/") {
		return frontendError(http.StatusNotFound, "game not found")
	}

	games, err := indexItems(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, game := range games {
		if game.PublicID != publicID {
			continue
		}
		if !game.Running {
			return frontendError(http.StatusNotFound, "game not found")
		}
		launchURL, err := fetchGameLaunchURL(r, game.IntegURLDemo)
		if err != nil {
			return frontendError(http.StatusBadGateway, "unable to launch game")
		}
		return inertia.Render("Game/Launch", inertia.Props{"url": launchURL})
	}

	return frontendError(http.StatusNotFound, "game not found")
}

func fetchGameLaunchURL(ctx context.Context, endpoint string) (string, error) {
	endpointURL, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || (endpointURL.Scheme != "http" && endpointURL.Scheme != "https") || endpointURL.Host == "" || endpointURL.User != nil {
		return "", fmt.Errorf("invalid game demo endpoint")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpointURL.String(), nil)
	if err != nil {
		return "", fmt.Errorf("create game demo request: %w", err)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("request game demo endpoint: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("game demo endpoint returned status %d", response.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
	if err != nil {
		return "", fmt.Errorf("read game demo response: %w", err)
	}
	if len(body) > 1<<20 {
		return "", fmt.Errorf("game demo response is too large")
	}

	var result struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("decode game demo response: %w", err)
	}

	if strings.TrimSpace(result.URL) == "" {
		return "", fmt.Errorf("missing game launch URL")
	}

	launchURL, err := url.Parse(strings.TrimSpace(result.URL))
	if err != nil || launchURL == nil {
		return "", fmt.Errorf("invalid game launch URL")
	}
	launchURL = endpointURL.ResolveReference(launchURL)
	if (launchURL.Scheme != "http" && launchURL.Scheme != "https") || launchURL.Host == "" || launchURL.User != nil {
		return "", fmt.Errorf("invalid game launch URL")
	}

	return launchURL.String(), nil
}

// IndexFrontend adapts Index's GameCatalog data to the legacy casino frontend format.
func IndexFrontend(r *web.Request) *web.Response {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(query) > 120 {
		return frontendError(http.StatusBadRequest, "search query is too long")
	}

	filter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("filter")))
	if filter == "" {
		filter = "all"
	}
	if filter != "all" && filter != "new" && filter != "favorites" {
		return frontendError(http.StatusBadRequest, "invalid catalog filter")
	}

	favorites := make(map[string]bool)
	if raw := r.URL.Query().Get("favorite_names"); raw != "" {
		var names []string
		if len(raw) > 16000 || json.Unmarshal([]byte(raw), &names) != nil {
			return frontendError(http.StatusBadRequest, "invalid favorite list")
		}
		for _, name := range names {
			if len(name) <= 200 {
				favorites[strings.ToLower(name)] = true
			}
		}
	}

	page := positiveInt(r.URL.Query().Get("page"), 1)
	pageSize := positiveInt(r.URL.Query().Get("page_size"), 9)
	if pageSize > 500 {
		pageSize = 500
	}

	records, err := indexItems(r)
	if err != nil {
		return web.Fail(err)
	}

	games := make([]frontendItem, 0, len(records))
	for _, record := range records {
		if query != "" && !strings.Contains(strings.ToLower(record.Name), strings.ToLower(query)) {
			continue
		}
		if filter == "favorites" && !favorites[strings.ToLower(record.Name)] {
			continue
		}

		rtp := ""
		if record.RTP != 0 {
			rtp = strconv.FormatFloat(record.RTP, 'f', -1, 64)
		}

		games = append(games, frontendItem{
			Name:                 record.Name,
			Stars:                "★★★★★",
			Tags:                 frontendGameTags(record.Running),
			Description:          record.Description,
			Badge:                "",
			Symbol:               "🎰",
			Colors:               copyFrontendColors(),
			MarkerColorName:      record.MarkerColorName,
			MarkerColor:          record.MarkerColor,
			ID:                   record.PublicID,
			LaunchURL:            frontendGameLaunchURL(record.PublicID, record.Running),
			ThumbnailURL:         record.Icon,
			CatalogHref:          record.Href,
			ConfigurationURL:     "",
			ConfigurationUIURL:   record.ConfigurationUI,
			BroadcastReceiverURL: record.BroadcastReceiver,
			DefaultThumbnailURL:  "/thumbnails/default.svg",
			RTP:                  rtp,
			ConfigHeight:         positiveString(record.Height),
			ConfigNumberOfReels:  positiveString(record.ReelsCount),
		})
	}

	if filter == "new" {
		filtered := games[:0]
		for _, game := range games {
			for _, tag := range game.Tags {
				if strings.EqualFold(tag, "new") {
					filtered = append(filtered, game)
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
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}

	return web.JSON(frontendPage{
		Games:      games[start:end],
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

func frontendGameTags(running bool) []string {
	if !running {
		return []string{"maintenance"}
	}
	return []string{"popular"}
}

func frontendGameLaunchURL(publicID string, running bool) string {
	if !running {
		return ""
	}
	return gameCatalogLaunchURL(publicID)
}

func copyFrontendColors() map[string]string {
	colors := make(map[string]string, len(frontendColors))
	for key, value := range frontendColors {
		colors[key] = value
	}
	return colors
}

func shuffleFrontendGames(games []frontendItem) error {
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

func positiveString(value int) string {
	if value < 1 {
		return ""
	}
	return strconv.Itoa(value)
}

func positiveInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func frontendError(status int, message string) *web.Response {
	return web.Fail(&web.Error{Status: status, Message: message})
}
