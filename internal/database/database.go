package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"json-storage/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Open(driver, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch strings.ToLower(driver) {
	case "sqlite":
		if dsn == "" {
			dsn = "./data/requests.db"
		}
		if dsn != ":memory:" && !strings.HasPrefix(dsn, "file:") {
			if err := os.MkdirAll(filepath.Dir(dsn), 0750); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
		dialector = sqlite.Open(dsn)
	case "postgres", "postgresql":
		dialector = postgres.Open(dsn)
	case "mysql":
		dialector = mysql.Open(dsn)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (supported: sqlite, postgres, mysql)", driver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// Older builds let GORM derive the ULID column name as "ul_id".
	// The canonical schema is "ulid". Rename the legacy column before
	// AutoMigrate so existing records remain intact.
	if db.Migrator().HasTable(&model.Request{}) {
		hasLegacyULID := db.Migrator().HasColumn(&model.Request{}, "ul_id")
		hasCanonicalULID := db.Migrator().HasColumn(&model.Request{}, "ulid")
		if hasLegacyULID && !hasCanonicalULID {
			if err := db.Migrator().RenameColumn(&model.Request{}, "ul_id", "ulid"); err != nil {
				return nil, fmt.Errorf("rename legacy ul_id column to ulid: %w", err)
			}
		} else if hasLegacyULID && hasCanonicalULID {
			return nil, fmt.Errorf("database contains both legacy ul_id and canonical ulid columns; resolve the duplicate columns before starting")
		}
	}

	// The previous stats primary key was (endpointCrc32, name). A period must
	// become part of the key, so rebuild the aggregate table when upgrading.
	legacyStatsTable := "stats_legacy_period_upgrade"
	needsStatsPeriodMigration := db.Migrator().HasTable("stats") && !db.Migrator().HasColumn("stats", "period")
	if needsStatsPeriodMigration {
		if db.Migrator().HasTable(legacyStatsTable) {
			return nil, fmt.Errorf("temporary migration table %q already exists; inspect it before restarting", legacyStatsTable)
		}
		if err := db.Migrator().RenameTable("stats", legacyStatsTable); err != nil {
			return nil, fmt.Errorf("prepare statistics period migration: %w", err)
		}
	}
	if err := db.AutoMigrate(&model.Request{}, &model.Stat{}); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	if needsStatsPeriodMigration {
		type legacyStat struct {
			EndpointCrc32 uint32 `gorm:"column:endpointCrc32"`
			Name          string
			Deposits      string
			Withdrawals   string
			TotalBet      string `gorm:"column:total_bet"`
			TotalWin      string `gorm:"column:total_win"`
			Count         uint64
		}
		var oldRows []legacyStat
		if err := db.Table(legacyStatsTable).Find(&oldRows).Error; err != nil {
			return nil, fmt.Errorf("read legacy statistics during period migration: %w", err)
		}
		for _, old := range oldRows {
			row := model.Stat{EndpointCrc32: old.EndpointCrc32, Name: old.Name, Period: "Unknown", Deposits: old.Deposits, Withdrawals: old.Withdrawals, TotalBet: old.TotalBet, TotalWin: old.TotalWin, Count: old.Count}
			if row.Deposits == "" {
				row.Deposits = "0"
			}
			if row.Withdrawals == "" {
				row.Withdrawals = "0"
			}
			if row.TotalBet == "" {
				row.TotalBet = "0"
			}
			if row.TotalWin == "" {
				row.TotalWin = "0"
			}
			if err := db.Create(&row).Error; err != nil {
				return nil, fmt.Errorf("preserve legacy statistics during period migration: %w", err)
			}
		}
		if err := db.Migrator().DropTable(legacyStatsTable); err != nil {
			return nil, fmt.Errorf("finish statistics period migration: %w", err)
		}
	}
	return db, nil
}
