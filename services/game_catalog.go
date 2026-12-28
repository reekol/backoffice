package services

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/models"
)

const gameCatalogLabelPrefix = "casino.instance.catalog."

const gameCatalogPublicIDAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func newGameCatalogPublicID(used map[string]bool) (string, error) {
	for attempt := 0; attempt < 100; attempt++ {
		var id strings.Builder
		for i := 0; i < 8; i++ {
			n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(len(gameCatalogPublicIDAlphabet))))
			if err != nil {
				return "", fmt.Errorf("generate public game ID: %w", err)
			}
			id.WriteByte(gameCatalogPublicIDAlphabet[n.Int64()])
		}
		candidate := id.String()
		if !used[candidate] {
			used[candidate] = true
			return candidate, nil
		}
	}
	return "", fmt.Errorf("could not allocate a unique 8-character public game ID")
}

var gameCatalogNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

type dockerContainerSummary struct {
	ID    string `json:"Id"`
	State string `json:"State"`
}

type dockerContainerInspect struct {
	Config struct {
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
}

type discoveredGameCatalog struct {
	ContainerID string
	State       string
	Labels      map[string]string
	Running     bool
}

type gameCatalogMarkerColor struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func chooseGameCatalogMarkerColor() (gameCatalogMarkerColor, error) {
	data, err := os.ReadFile("public/win_types.json")
	if err != nil {
		return gameCatalogMarkerColor{}, fmt.Errorf("read win_types.json: %w", err)
	}
	var config struct {
		ColorPrizes []gameCatalogMarkerColor `json:"colorPrizes"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return gameCatalogMarkerColor{}, fmt.Errorf("decode win_types.json: %w", err)
	}
	if len(config.ColorPrizes) == 0 {
		return gameCatalogMarkerColor{}, fmt.Errorf("win_types.json contains no color prizes")
	}
	index, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(len(config.ColorPrizes))))
	if err != nil {
		return gameCatalogMarkerColor{}, fmt.Errorf("choose GameCatalog marker color: %w", err)
	}
	selected := config.ColorPrizes[index.Int64()]
	if strings.TrimSpace(selected.Name) == "" || strings.TrimSpace(selected.Color) == "" {
		return gameCatalogMarkerColor{}, fmt.Errorf("win_types.json contains an invalid color prize")
	}
	return selected, nil
}

func startGameCatalogDiscovery(ctx context.Context) {
	host := strings.TrimSpace(os.Getenv("RR_DOCKER_HOST"))
	if host == "" {
		log.Printf("Game catalog discovery disabled: RR_DOCKER_HOST is not configured")
		return
	}

	client, baseURL, err := gameCatalogDockerClient(host)
	if err != nil {
		log.Printf("Game catalog discovery disabled: %v", err)
		return
	}

	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		for {
			scanCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
			if err := reconcileGameCatalog(scanCtx, client, baseURL); err != nil {
				log.Printf("Game catalog reconciliation failed: %v", err)
			}
			cancel()

			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func gameCatalogDockerClient(host string) (*http.Client, string, error) {
	if strings.HasPrefix(host, "unix://") {
		socket := strings.TrimPrefix(host, "unix://")
		if socket == "" {
			return nil, "", fmt.Errorf("RR_DOCKER_HOST has an empty Unix socket path")
		}
		transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket)
		}}
		return &http.Client{Transport: transport, Timeout: 12 * time.Second}, "http://docker", nil
	}

	parsed, err := url.Parse(host)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return nil, "", fmt.Errorf("RR_DOCKER_HOST must be unix:///path or an http(s) Docker socket-proxy URL")
	}
	return &http.Client{Timeout: 12 * time.Second}, strings.TrimRight(host, "/"), nil
}

func reconcileGameCatalog(ctx context.Context, client *http.Client, baseURL string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/containers/json?all=1", nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Docker list returned HTTP %d", response.StatusCode)
	}

	var containers []dockerContainerSummary
	if err := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&containers); err != nil {
		return fmt.Errorf("decode Docker container list: %w", err)
	}

	discovered := make(map[string]discoveredGameCatalog)
	groupMatches := 0
	for _, container := range containers {
		if container.ID == "" {
			continue
		}
		inspectRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/containers/"+url.PathEscape(container.ID)+"/json", nil)
		if err != nil {
			return err
		}
		inspectResponse, err := client.Do(inspectRequest)
		if err != nil {
			return err
		}
		if inspectResponse.StatusCode != http.StatusOK {
			inspectResponse.Body.Close()
			return fmt.Errorf("Docker inspect for %s returned HTTP %d", container.ID, inspectResponse.StatusCode)
		}

		var inspected dockerContainerInspect
		decodeErr := json.NewDecoder(io.LimitReader(inspectResponse.Body, 2<<20)).Decode(&inspected)
		inspectResponse.Body.Close()
		if decodeErr != nil {
			return fmt.Errorf("decode Docker inspect for %s: %w", container.ID, decodeErr)
		}

		labels := inspected.Config.Labels
		if strings.TrimSpace(labels[gameCatalogLabelPrefix+"group"]) != "Games" {
			continue
		}
		groupMatches++

		name := strings.TrimSpace(labels[gameCatalogLabelPrefix+"name"])
		if !gameCatalogNamePattern.MatchString(name) {
			log.Printf("ignoring game container with invalid catalog name %q", name)
			continue
		}

		game := discoveredGameCatalog{
			ContainerID: container.ID,
			State:       container.State,
			Labels:      labels,
			Running:     strings.EqualFold(container.State, "running"),
		}
		_, exists := discovered[name]
		if !exists || game.Running {
			discovered[name] = game
		}
	}

	if len(containers) > 0 && groupMatches == 0 {
		log.Printf("no containers have label %sgroup=Games; Game Catalog will be empty", gameCatalogLabelPrefix)
	}
	if err := syncGameCatalogRecords(ctx, discovered); err != nil {
		return err
	}
	log.Printf("Game catalog scan: containers=%d game_label_matches=%d games=%d", len(containers), groupMatches, len(discovered))
	return nil
}

type gameConfigurationMetadata struct {
	Height     int
	ReelsCount int
	Mode       string
	RTP        float64
}

func fetchGameConfigurationMetadata(ctx context.Context, configurationURL string) (gameConfigurationMetadata, error) {
	var metadata gameConfigurationMetadata
	configurationURL = strings.TrimSpace(configurationURL)
	if configurationURL == "" {
		return metadata, fmt.Errorf("configuration URL is empty")
	}

	parsed, err := url.Parse(configurationURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return metadata, fmt.Errorf("configuration must be an absolute HTTP(S) URL")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return metadata, err
	}
	client := &http.Client{Timeout: 8 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return metadata, fmt.Errorf("fetch configuration: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return metadata, fmt.Errorf("configuration URL returned HTTP %d", response.StatusCode)
	}

	var payload any
	if err := json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(&payload); err != nil {
		return metadata, fmt.Errorf("decode configuration JSON: %w", err)
	}

	metadata.Height = jsonInt(findConfigurationValue(payload, "Height"))
	metadata.Mode = jsonString(findConfigurationValue(payload, "Mode"))
	metadata.RTP = jsonFloat(findConfigurationValue(payload, "RTP"))

	reels := findConfigurationValue(payload, "Reels")
	switch value := reels.(type) {
	case []any:
		metadata.ReelsCount = len(value)
	case string:
		if count, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
			metadata.ReelsCount = count
		}
	case float64:
		metadata.ReelsCount = int(value)
	}
	return metadata, nil
}

func findConfigurationValue(value any, key string) any {
	switch current := value.(type) {
	case map[string]any:
		for name, child := range current {
			if strings.EqualFold(name, key) {
				return child
			}
		}
		for _, child := range current {
			if found := findConfigurationValue(child, key); found != nil {
				return found
			}
		}
	case []any:
		for _, child := range current {
			if found := findConfigurationValue(child, key); found != nil {
				return found
			}
		}
	}
	return nil
}

func jsonInt(value any) int {
	switch current := value.(type) {
	case float64:
		return int(current)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(current))
		return n
	}
	return 0
}

func jsonFloat(value any) float64 {
	switch current := value.(type) {
	case float64:
		return current
	case string:
		n, _ := strconv.ParseFloat(strings.TrimSpace(current), 64)
		return n
	}
	return 0
}

func jsonString(value any) string {
	if current, ok := value.(string); ok {
		return current
	}
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func syncGameCatalogRecords(ctx context.Context, discovered map[string]discoveredGameCatalog) error {
	existing, err := model.Query[models.GameCatalog]().Get(ctx)
	if err != nil {
		return fmt.Errorf("load current Game Catalog: %w", err)
	}

	byName := make(map[string]models.GameCatalog, len(existing))
	usedPublicIDs := make(map[string]bool, len(existing))
	for _, record := range existing {
		byName[record.Name] = record
		if record.PublicID != nil && *record.PublicID != "" {
			usedPublicIDs[*record.PublicID] = true
		}
	}

	for name, source := range discovered {
		labelsJSON, err := json.Marshal(source.Labels)
		if err != nil {
			return fmt.Errorf("encode labels for %s: %w", name, err)
		}
		record := byName[name]
		if record.MarkerColorName == "" || record.MarkerColor == "" {
			markerColor, err := chooseGameCatalogMarkerColor()
			if err != nil {
				return fmt.Errorf("assign marker color to Game Catalog %s: %w", name, err)
			}
			record.MarkerColorName = markerColor.Name
			record.MarkerColor = markerColor.Color
		}
		if record.PublicID == nil || *record.PublicID == "" {
			publicID, err := newGameCatalogPublicID(usedPublicIDs)
			if err != nil {
				return err
			}
			record.PublicID = &publicID
		}
		record.ContainerID = source.ContainerID
		record.Name = name
		record.Group = source.Labels[gameCatalogLabelPrefix+"group"]
		record.Description = source.Labels[gameCatalogLabelPrefix+"description"]
		record.Icon = source.Labels[gameCatalogLabelPrefix+"icon"]
		record.Href = source.Labels[gameCatalogLabelPrefix+"href"]
		record.IntegURLDemo = source.Labels[gameCatalogLabelPrefix+"integUrlDemo"]
		record.Configuration = source.Labels[gameCatalogLabelPrefix+"configuration"]
		if metadata, err := fetchGameConfigurationMetadata(ctx, record.Configuration); err != nil {
			log.Printf("Game Catalog %s configuration metadata unavailable: %v", name, err)
		} else {
			record.Height = metadata.Height
			record.ReelsCount = metadata.ReelsCount
			record.Mode = metadata.Mode
			record.RTP = metadata.RTP
		}
		record.ConfigurationUI = source.Labels[gameCatalogLabelPrefix+"configurationUi"]
		record.BroadcastReceiver = source.Labels[gameCatalogLabelPrefix+"broadcastReceiver"]
		record.State = source.State
		record.Running = source.Running
		record.Labels = string(labelsJSON)
		record.LastSeenAt = time.Now()

		if record.ID == 0 {
			if err := model.Create(ctx, &record); err != nil {
				return fmt.Errorf("create Game Catalog record %s: %w", name, err)
			}
		} else if err := model.Save(ctx, &record); err != nil {
			return fmt.Errorf("update Game Catalog record %s: %w", name, err)
		}
		delete(byName, name)
	}

	for _, stale := range byName {
		if err := model.Delete(ctx, &stale); err != nil {
			return fmt.Errorf("remove stale Game Catalog record %s: %w", stale.Name, err)
		}
	}
	return nil
}
