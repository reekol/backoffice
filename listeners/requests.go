package listeners

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/realtime"
)

// OnRequestCreate runs after a Request model has been created.
func OnRequestCreate(ctx context.Context, event model.Created[models.Request]) error {
	request := event.Model
	slog.InfoContext(ctx, "request created", "id", request.ID, "ulid", request.ULID, "type", request.Type, "status", request.Status, "engine_id", request.EngineID)

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		return adjustRequestStats(ctx, request, 1)
	}); err != nil {
		return err
	}
	realtime.Publish("requests", "created")
	realtime.Publish("stats", "updated")
	return nil
}

// OnRequestUpdate reverses the previous contribution and applies the updated
// request values, including changes to its JSON, integration, or timestamp.
func OnRequestUpdate(ctx context.Context, event model.Updated[models.Request]) error {
	request := event.Model
	realtime.Publish("requests", "updated")
	slog.InfoContext(ctx, "request updated", "id", request.ID, "ulid", request.ULID, "type", request.Type, "status", request.Status, "engine_id", request.EngineID)

	previous := request
	relevant := false
	for _, change := range event.Changes {
		switch change.Column {
		case "json":
			previous.JSON = change.Old.(string)
			relevant = true
		case "integration_id":
			previous.IntegrationID = cloneIntegrationID(change.Old)
			relevant = true
		case "timestamp":
			previous.Timestamp = change.Old.(time.Time)
			relevant = true
		}
	}
	if !relevant {
		return nil
	}

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := adjustRequestStats(ctx, previous, -1); err != nil {
			return err
		}
		return adjustRequestStats(ctx, request, 1)
	}); err != nil {
		return err
	}
	realtime.Publish("stats", "updated")
	return nil
}

// OnRequestDelete removes the deleted request's contribution from Stats.
func OnRequestDelete(ctx context.Context, event model.Deleted[models.Request]) error {
	request := event.Model
	slog.InfoContext(ctx, "request deleted", "id", request.ID, "ulid", request.ULID, "type", request.Type, "status", request.Status, "engine_id", request.EngineID)

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		return adjustRequestStats(ctx, request, -1)
	}); err != nil {
		return err
	}
	realtime.Publish("requests", "deleted")
	realtime.Publish("stats", "updated")
	return nil
}

func cloneIntegrationID(value any) *int64 {
	if value == nil {
		return nil
	}
	id, ok := value.(*int64)
	if !ok || id == nil {
		return nil
	}
	cloned := *id
	return &cloned
}

func adjustRequestStats(ctx context.Context, request models.Request, direction float64) error {
	deposit, withdrawal, eligible := requestAmounts(request.JSON)
	if !eligible || request.IntegrationID == nil || request.Timestamp.IsZero() {
		return nil
	}

	integration, err := model.Query[models.Integration]().
		WhereEq("id", *request.IntegrationID).
		First(ctx)
	if err != nil {
		return err
	}

	month := time.Date(request.Timestamp.UTC().Year(), request.Timestamp.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	depositsName := fmt.Sprintf("stats.%s.%s.eur.deposits", integration.Name, month.Format("2006-01"))
	withdrawalsName := fmt.Sprintf("stats.%s.%s.eur.withdrawals", integration.Name, month.Format("2006-01"))
	ggrName := fmt.Sprintf("stats.%s.%s.eur.ggr", integration.Name, month.Format("2006-01"))
	holdName := fmt.Sprintf("stats.%s.%s.eur.hold", integration.Name, month.Format("2006-01"))

	if deposit != 0 {
		if err := adjustStat(ctx, depositsName, month, *request.IntegrationID, deposit*direction); err != nil {
			return err
		}
	}
	if withdrawal != 0 {
		if err := adjustStat(ctx, withdrawalsName, month, *request.IntegrationID, withdrawal*direction); err != nil {
			return err
		}
	}

	depositTotal, err := statValue(ctx, depositsName)
	if err != nil {
		return err
	}
	withdrawalTotal, err := statValue(ctx, withdrawalsName)
	if err != nil {
		return err
	}

	ggr := withdrawalTotal - depositTotal
	if err := setStat(ctx, ggrName, month, *request.IntegrationID, ggr); err != nil {
		return err
	}
	return setStat(ctx, holdName, month, *request.IntegrationID, ggr*integration.Hold/100)
}

// adjustStat applies a delta through the Stats model so create/update lifecycle
// events run and downstream invoice synchronization sees the complete model.
func adjustStat(ctx context.Context, name string, month time.Time, integrationID int64, delta float64) error {
	rows, err := model.Query[models.Stats]().WhereEq("name", name).Limit(1).Get(ctx)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		stat := models.Stats{Name: name, Value: delta, Time: month, IntegrationID: int64Pointer(integrationID)}
		return model.Create(ctx, &stat)
	}

	stat := rows[0]
	stat.Value += delta
	stat.Time = month
	stat.IntegrationID = int64Pointer(integrationID)
	return model.Save(ctx, &stat)
}

// setStat stores a calculated total through the Stats model lifecycle.
func setStat(ctx context.Context, name string, month time.Time, integrationID int64, value float64) error {
	rows, err := model.Query[models.Stats]().WhereEq("name", name).Limit(1).Get(ctx)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		stat := models.Stats{Name: name, Value: value, Time: month, IntegrationID: int64Pointer(integrationID)}
		return model.Create(ctx, &stat)
	}

	stat := rows[0]
	stat.Value = value
	stat.Time = month
	stat.IntegrationID = int64Pointer(integrationID)
	return model.Save(ctx, &stat)
}

func statValue(ctx context.Context, name string) (float64, error) {
	rows, err := model.Query[models.Stats]().WhereEq("name", name).Limit(1).Get(ctx)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].Value, nil
}

func int64Pointer(value int64) *int64 {
	return &value
}

// requestAmounts accepts only a numeric top-level status equal to 1. Amounts
// may be JSON numbers or numeric strings; absent or invalid amounts are zero.
func requestAmounts(raw string) (deposit, withdrawal float64, eligible bool) {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return 0, 0, false
	}

	var status json.Number
	if err := json.Unmarshal(payload["status"], &status); err != nil {
		return 0, 0, false
	}
	statusValue, err := status.Float64()
	if err != nil || statusValue != 1 {
		return 0, 0, false
	}

	return jsonAmount(payload["deposit_eur"]), jsonAmount(payload["withdraw_eur"]), true
}

func jsonAmount(raw json.RawMessage) float64 {
	if len(raw) == 0 || string(raw) == "null" {
		return 0
	}

	var number json.Number
	if err := json.Unmarshal(raw, &number); err == nil {
		value, err := number.Float64()
		if err == nil && !math.IsNaN(value) && !math.IsInf(value, 0) {
			return value
		}
		return 0
	}

	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return 0
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}
