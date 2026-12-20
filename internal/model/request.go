package model

import (
	"time"

	"gorm.io/datatypes"
)

type Request struct {
	ID            uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	EndpointCrc32 uint32         `gorm:"column:endpointCrc32;not null;default:0;index" json:"endpointCrc32"`
	ULID          string         `gorm:"column:ulid;type:varchar(255);uniqueIndex;not null" json:"ulid"`
	JSON          datatypes.JSON `gorm:"type:json;not null" json:"json"`
	Headers       datatypes.JSON `gorm:"type:json;not null" json:"headers"`
	Timestamp     time.Time      `gorm:"not null;index;autoCreateTime" json:"timestamp"`
}

func (Request) TableName() string { return "requests" }
