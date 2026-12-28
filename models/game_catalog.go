package models

import "time"

// GameCatalog is the current Docker-discovered game label snapshot.
type GameCatalog struct {
	ID                   int64     `json:"id"`
	PublicID             *string   `json:"public_id"`
	ContainerID          string    `json:"container_id"`
	Name                 string    `json:"name"`
	Group                string    `json:"group"`
	Description          string    `json:"description"`
	Icon                 string    `json:"icon"`
	Href                 string    `json:"href"`
	IntegURLDemo         string    `json:"integ_url_demo" db:"integ_url_demo"`
	Configuration        string    `json:"configuration"`
	Height               int       `json:"height"`
	ReelsCount           int       `json:"reels_count"`
	Mode                 string    `json:"mode"`
	RTP                  float64   `json:"rtp"`
	ConfigurationUI      string    `json:"configuration_ui" db:"configuration_ui"`
	BroadcastReceiver    string    `json:"broadcast_receiver"`
	MarkerColorName      string    `json:"marker_color_name" db:"marker_color_name"`
	MarkerColor          string    `json:"marker_color" db:"marker_color"`
	State                string    `json:"state"`
	Running              bool      `json:"running"`
	Labels               string    `json:"labels"`
	LastSeenAt           time.Time `json:"last_seen_at"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// TableName keeps the model aligned with the existing game_catalog migration.
func (GameCatalog) TableName() string {
	return "game_catalog"
}
