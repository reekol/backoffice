package model

// Stat stores transaction aggregates grouped by endpoint CRC32, engine name, and UTC year-month.
type Stat struct {
	EndpointCrc32 uint32 `gorm:"column:endpointCrc32;primaryKey;autoIncrement:false" json:"endpointCrc32"`
	Name          string `gorm:"primaryKey;size:255;not null" json:"name"`
	Period        string `gorm:"primaryKey;size:7;not null" json:"period"`
	Deposits      string `gorm:"type:text;not null;default:0" json:"deposits"`
	Withdrawals   string `gorm:"type:text;not null;default:0" json:"withdrawals"`
	TotalBet      string `gorm:"type:text;not null;default:0" json:"totalBet"`
	TotalWin      string `gorm:"type:text;not null;default:0" json:"totalWin"`
	RTP           string `gorm:"-" json:"rtp"`
	Count         uint64 `gorm:"not null;default:0" json:"count"`
}

func (Stat) TableName() string { return "stats" }
