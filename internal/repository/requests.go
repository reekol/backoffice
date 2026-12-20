package repository

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"json-storage/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RequestRepository interface {
	Create(ctx context.Context, request *model.Request, stat *model.Stat) error
	ListStats(ctx context.Context) ([]model.Stat, error)
	GetByULID(ctx context.Context, id string) (*model.Request, error)
	List(ctx context.Context, limit, offset int, since, until *time.Time, ulidSearch string) ([]model.Request, int64, error)
	Delete(ctx context.Context, id string) error
}

type GORMRequestRepository struct{ db *gorm.DB }

func NewGORMRequestRepository(db *gorm.DB) *GORMRequestRepository {
	return &GORMRequestRepository{db: db}
}

func (r *GORMRequestRepository) Create(ctx context.Context, request *model.Request, stat *model.Stat) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(request).Error; err != nil {
			return err
		}
		if stat == nil {
			return nil
		}

		// Ensure the aggregate row exists, then lock/read it and add exact decimal
		// values in Go. SQL floating-point arithmetic is deliberately avoided.
		seed := model.Stat{EndpointCrc32: stat.EndpointCrc32, Name: stat.Name, Period: stat.Period, Deposits: "0", Withdrawals: "0", TotalBet: "0", TotalWin: "0"}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&seed).Error; err != nil {
			return err
		}
		var current model.Stat
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("endpointCrc32 = ? AND name = ? AND period = ?", stat.EndpointCrc32, stat.Name, stat.Period).
			First(&current).Error; err != nil {
			return err
		}

		deposits, ok := new(big.Rat).SetString(current.Deposits)
		if !ok {
			return fmt.Errorf("invalid stored deposits value %q", current.Deposits)
		}
		depositDelta, ok := new(big.Rat).SetString(stat.Deposits)
		if !ok {
			return fmt.Errorf("invalid deposit increment %q", stat.Deposits)
		}
		withdrawals, ok := new(big.Rat).SetString(current.Withdrawals)
		if !ok {
			return fmt.Errorf("invalid stored withdrawals value %q", current.Withdrawals)
		}
		withdrawalDelta, ok := new(big.Rat).SetString(stat.Withdrawals)
		if !ok {
			return fmt.Errorf("invalid withdrawal increment %q", stat.Withdrawals)
		}
		totalBet, ok := new(big.Rat).SetString(current.TotalBet)
		if !ok {
			return fmt.Errorf("invalid stored total_bet value %q", current.TotalBet)
		}
		betDelta, ok := new(big.Rat).SetString(stat.TotalBet)
		if !ok {
			return fmt.Errorf("invalid total_bet increment %q", stat.TotalBet)
		}
		totalWin, ok := new(big.Rat).SetString(current.TotalWin)
		if !ok {
			return fmt.Errorf("invalid stored total_win value %q", current.TotalWin)
		}
		winDelta, ok := new(big.Rat).SetString(stat.TotalWin)
		if !ok {
			return fmt.Errorf("invalid total_win increment %q", stat.TotalWin)
		}

		deposits.Add(deposits, depositDelta)
		withdrawals.Add(withdrawals, withdrawalDelta)
		totalBet.Add(totalBet, betDelta)
		totalWin.Add(totalWin, winDelta)
		updated := map[string]interface{}{
			"deposits":    decimalRatString(deposits),
			"withdrawals": decimalRatString(withdrawals),
			"total_bet":   decimalRatString(totalBet),
			"total_win":   decimalRatString(totalWin),
			"count":       gorm.Expr("count + 1"),
		}
		return tx.Model(&model.Stat{}).
			Where("endpointCrc32 = ? AND name = ? AND period = ?", stat.EndpointCrc32, stat.Name, stat.Period).
			Updates(updated).Error
	})
}

func decimalRatString(value *big.Rat) string {
	if value == nil || value.Sign() == 0 {
		return "0"
	}
	den := new(big.Int).Set(value.Denom())
	rem := new(big.Int)
	twos, fives := 0, 0
	for {
		q := new(big.Int)
		q.QuoRem(den, big.NewInt(2), rem)
		if rem.Sign() != 0 {
			break
		}
		den = q
		twos++
	}
	for {
		q := new(big.Int)
		q.QuoRem(den, big.NewInt(5), rem)
		if rem.Sign() != 0 {
			break
		}
		den = q
		fives++
	}
	scale := twos
	if fives > scale {
		scale = fives
	}
	result := value.FloatString(scale)
	if strings.Contains(result, ".") {
		result = strings.TrimRight(strings.TrimRight(result, "0"), ".")
	}
	if result == "-0" || result == "" {
		return "0"
	}
	return result
}

func (r *GORMRequestRepository) ListStats(ctx context.Context) ([]model.Stat, error) {
	var stats []model.Stat
	err := r.db.WithContext(ctx).Order("endpointCrc32 ASC").Order("name ASC").Order("period ASC").Find(&stats).Error
	return stats, err
}

func (r *GORMRequestRepository) GetByULID(ctx context.Context, id string) (*model.Request, error) {
	var request model.Request
	err := r.db.WithContext(ctx).Where("ulid = ?", id).First(&request).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *GORMRequestRepository) List(ctx context.Context, limit, offset int, since, until *time.Time, ulidSearch string) ([]model.Request, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Request{})
	if since != nil {
		query = query.Where("timestamp >= ?", *since)
	}
	if until != nil {
		query = query.Where("timestamp <= ?", *until)
	}
	if ulidSearch != "" {
		// Use case-sensitive substring matching across supported SQL dialects.
		// INSTR is case-sensitive in SQLite; POSITION is case-sensitive in PostgreSQL;
		// MySQL needs BINARY operands because common collations ignore case.
		switch r.db.Dialector.Name() {
		case "sqlite":
			query = query.Where("instr(ulid, ?) > 0", ulidSearch)
		case "postgres":
			query = query.Where("POSITION(? IN ulid) > 0", ulidSearch)
		case "mysql":
			query = query.Where("LOCATE(BINARY ?, BINARY ulid) > 0", ulidSearch)
		default:
			query = query.Where("POSITION(? IN ulid) > 0", ulidSearch)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var requests []model.Request
	err := query.Order("timestamp DESC").Order("id DESC").Limit(limit).Offset(offset).Find(&requests).Error
	return requests, total, err
}

func (r *GORMRequestRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("ulid = ?", id).Delete(&model.Request{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
