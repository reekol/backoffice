package gamecatalog

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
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
	Running           bool    `json:"running"`
}

type frontendItem struct {
	Name                 string            `json:"name"`
	Stars                string            `json:"stars"`
	Tags                 []string          `json:"tags"`
	Description          string            `json:"descr"`
	Badge                string            `json:"badge"`
	Symbol               string            `json:"symbol"`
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
	if filter != "all" && filter != "favorites" {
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


// Thumbnail palette results are cached, including the image bytes, so each
// thumbnail is fetched once per cache lifetime and served to the browser as a
// same-origin data URL. This avoids both duplicate remote downloads and CORS.
var thumbnailPaletteCache = struct {
    sync.Mutex
    values map[string]thumbnailPaletteEntry
}{values: make(map[string]thumbnailPaletteEntry)}

type thumbnailPaletteEntry struct {
    result thumbnailPaletteResult
    expires time.Time
}

type thumbnailPaletteResult struct {
    Accent string `json:"accent"`
    DataURL string `json:"data_url"`
}

// ThumbnailPalette returns a same-origin palette and image for a catalog game.
func ThumbnailPalette(r *web.Request) *web.Response {
    const prefix = "/frontend/game-palette/"
    if !strings.HasPrefix(r.URL.Path, prefix) {
        return frontendError(http.StatusNotFound, "game not found")
    }
    publicID := strings.TrimPrefix(r.URL.Path, prefix)
    if publicID == "" || strings.Contains(publicID, "/") {
        return frontendError(http.StatusNotFound, "game not found")
    }

    games, err := indexItems(r)
    if err != nil {
        return web.Fail(err)
    }
    for _, game := range games {
        if game.PublicID != publicID || strings.TrimSpace(game.Icon) == "" {
            continue
        }
        result, err := cachedThumbnailPalette(r, game.Icon)
        if err != nil {
            return frontendError(http.StatusBadGateway, "thumbnail palette unavailable")
        }
        return web.JSON(result)
    }
    return frontendError(http.StatusNotFound, "game not found")
}

func cachedThumbnailPalette(ctx context.Context, imageURL string) (thumbnailPaletteResult, error) {
    thumbnailPaletteCache.Lock()
    if entry, ok := thumbnailPaletteCache.values[imageURL]; ok && time.Now().Before(entry.expires) {
        thumbnailPaletteCache.Unlock()
        return entry.result, nil
    }
    thumbnailPaletteCache.Unlock()

    result, err := fetchThumbnailPalette(ctx, imageURL)
    if err != nil {
        return thumbnailPaletteResult{}, err
    }
    thumbnailPaletteCache.Lock()
    if len(thumbnailPaletteCache.values) >= 64 {
        var oldestKey string
        var oldest time.Time
        for key, entry := range thumbnailPaletteCache.values {
            if oldest.IsZero() || entry.expires.Before(oldest) {
                oldestKey, oldest = key, entry.expires
            }
        }
        delete(thumbnailPaletteCache.values, oldestKey)
    }
    thumbnailPaletteCache.values[imageURL] = thumbnailPaletteEntry{result: result, expires: time.Now().Add(30 * time.Minute)}
    thumbnailPaletteCache.Unlock()
    return result, nil
}

func fetchThumbnailPalette(ctx context.Context, imageURL string) (thumbnailPaletteResult, error) {
    parsed, err := url.Parse(strings.TrimSpace(imageURL))
    if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil {
        return thumbnailPaletteResult{}, fmt.Errorf("invalid thumbnail URL")
    }
    port := parsed.Port()
    if port == "" {
        if parsed.Scheme == "https" {
            port = "443"
        } else {
            port = "80"
        }
    }
    if (parsed.Scheme == "https" && port != "443") || (parsed.Scheme == "http" && port != "80") {
        return thumbnailPaletteResult{}, fmt.Errorf("unsupported thumbnail port")
    }

    transport := &http.Transport{
        Proxy: nil,
        DisableKeepAlives: true,
        DialContext: func(dialCtx context.Context, network, _ string) (net.Conn, error) {
            addresses, lookupErr := net.DefaultResolver.LookupIPAddr(dialCtx, parsed.Hostname())
            if lookupErr != nil {
                return nil, lookupErr
            }
            for _, address := range addresses {
                ip := address.IP
                if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast() {
                    continue
                }
                return (&net.Dialer{Timeout: 4 * time.Second}).DialContext(dialCtx, network, net.JoinHostPort(ip.String(), port))
            }
            return nil, fmt.Errorf("thumbnail host does not resolve to a public address")
        },
    }
    defer transport.CloseIdleConnections()
    client := &http.Client{
        Transport: transport,
        Timeout: 7 * time.Second,
        CheckRedirect: func(*http.Request, []*http.Request) error {
            return http.ErrUseLastResponse
        },
    }
    request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
    if err != nil {
        return thumbnailPaletteResult{}, err
    }
    response, err := client.Do(request)
    if err != nil {
        return thumbnailPaletteResult{}, err
    }
    defer response.Body.Close()
    if response.StatusCode != http.StatusOK {
        return thumbnailPaletteResult{}, fmt.Errorf("thumbnail returned HTTP %d", response.StatusCode)
    }
    if response.ContentLength > 2<<20 {
        return thumbnailPaletteResult{}, fmt.Errorf("thumbnail is too large")
    }
    body, err := io.ReadAll(io.LimitReader(response.Body, (2<<20)+1))
    if err != nil || len(body) == 0 || len(body) > 2<<20 {
        return thumbnailPaletteResult{}, fmt.Errorf("unable to read thumbnail")
    }

    contentType := strings.ToLower(strings.TrimSpace(strings.Split(response.Header.Get("Content-Type"), ";")[0]))
    switch contentType {
    case "image/png", "image/jpeg", "image/gif", "image/webp", "image/avif":
    default:
        contentType = http.DetectContentType(body)
        switch contentType {
        case "image/png", "image/jpeg", "image/gif", "image/webp", "image/avif":
        default:
            return thumbnailPaletteResult{}, fmt.Errorf("unsupported thumbnail content type")
        }
    }

    accent := "hsl(260 38% 52%)"
    if config, _, configErr := image.DecodeConfig(bytes.NewReader(body)); configErr == nil {
        if config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 || int64(config.Width)*int64(config.Height) > 16_000_000 {
            return thumbnailPaletteResult{}, fmt.Errorf("thumbnail dimensions are too large")
        }
        if decoded, _, decodeErr := image.Decode(bytes.NewReader(body)); decodeErr == nil {
            accent = dominantThumbnailAccent(decoded)
        }
    }
    return thumbnailPaletteResult{
        Accent: accent,
        DataURL: "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(body),
    }, nil
}

func dominantThumbnailAccent(source image.Image) string {
    bounds := source.Bounds()
    bins := make([]float64, 24)
    stepX := max(1, bounds.Dx()/48)
    stepY := max(1, bounds.Dy()/48)
    for y := bounds.Min.Y; y < bounds.Max.Y; y += stepY {
        for x := bounds.Min.X; x < bounds.Max.X; x += stepX {
            r, g, b, a := source.At(x, y).RGBA()
            if a < 0x7000 {
                continue
            }
            red, green, blue := float64(r)/65535, float64(g)/65535, float64(b)/65535
            high := math.Max(red, math.Max(green, blue))
            low := math.Min(red, math.Min(green, blue))
            delta := high-low
            lightness := (high+low)/2
            if delta < 0.055 || lightness < 0.09 || lightness > 0.88 {
                continue
            }
            saturation := delta/(1-math.Abs(2*lightness-1))
            var hue float64
            switch high {
            case red:
                hue = math.Mod((green-blue)/delta, 6)
            case green:
                hue = (blue-red)/delta+2
            default:
                hue = (red-green)/delta+4
            }
            hue = math.Mod(hue*60+360, 360)
            weight := saturation*(0.35+(1-math.Abs(lightness-0.5)))
            bins[int(hue/15)%24] += weight
        }
    }
    best := 0
    for i := 1; i < len(bins); i++ {
        if bins[i] > bins[best] {
            best = i
        }
    }
    if bins[best] < 0.5 {
        return "hsl(260 38% 52%)"
    }
    return fmt.Sprintf("hsl(%d 58%% 54%%)", best*15+7)
}
