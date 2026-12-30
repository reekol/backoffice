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
	if deposit != 0 {
		if err := adjustStat(ctx, fmt.Sprintf("stats.%s.%s.eur.deposits", integration.Name, month.Format("2006-01")), month, *request.IntegrationID, deposit*direction); err != nil {
			return err
		}
	}
	if withdrawal != 0 {
		if err := adjustStat(ctx, fmt.Sprintf("stats.%s.%s.eur.withdrawals", integration.Name, month.Format("2006-01")), month, *request.IntegrationID, withdrawal*direction); err != nil {
			return err
		}
	}

	depositsName := fmt.Sprintf("stats.%s.%s.eur.deposits", integration.Name, month.Format("2006-01"))
	withdrawalsName := fmt.Sprintf("stats.%s.%s.eur.withdrawals", integration.Name, month.Format("2006-01"))
	ggrName := fmt.Sprintf("stats.%s.%s.eur.ggr", integration.Name, month.Format("2006-01"))

	deposits, err := db.Table("stats").WhereEq("name", depositsName).Get[models.Stats](ctx)
	if err != nil {
		return err
	}
	withdrawals, err := db.Table("stats").WhereEq("name", withdrawalsName).Get[models.Stats](ctx)
	if err != nil {
		return err
	}

	var depositTotal, withdrawalTotal float64
	if len(deposits) > 0 {
		depositTotal = deposits[0].Value
	}
	if len(withdrawals) > 0 {
		withdrawalTotal = withdrawals[0].Value
	}

	ggr := withdrawalTotal - depositTotal
	if _, err := db.Table("stats").UpsertSet(ctx,
		[]db.Values{{"name": ggrName, "value": ggr, "time": month, "integration_id": *request.IntegrationID}},
		[]string{"name"},
		db.Values{"value": db.Excluded("value"), "time": db.Excluded("time"), "integration_id": db.Excluded("integration_id")},
	); err != nil {
		return err
	}

	// Create the relational invoice identity when the first eligible request
	// contributes to a month. Integration page reads remain read-only.
	invoiceExists, err := db.Table("invoice_payments").
		WhereEq("integration_id", *request.IntegrationID).
		WhereEq("month", month.Format("2006-01")).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !invoiceExists {
		status := "Proforma"
		if month.Before(time.Now().UTC().Truncate(24 * time.Hour).AddDate(0, -int(time.Now().UTC().Month())+1, 0)) {
			status = "Unpaid"
		}
		now := time.Now().UTC()
		if _, err := db.Table("invoice_payments").Insert(ctx, db.Values{
			"integration_id": *request.IntegrationID,
			"month":           month.Format("2006-01"),
			"status":          status,
			"created_at":      now,
			"updated_at":      now,
		}); err != nil {
			return fmt.Errorf("create invoice identity for integration %d and month %s: %w", *request.IntegrationID, month.Format("2006-01"), err)
		}
	}

	holdName := fmt.Sprintf("stats.%s.%s.eur.hold", integration.Name, month.Format("2006-01"))
	_, err = db.Table("stats").UpsertSet(ctx,
		[]db.Values{{"name": holdName, "value": ggr * integration.Hold / 100, "time": month, "integration_id": *request.IntegrationID}},
		[]string{"name"},
		db.Values{"value": db.Excluded("value"), "time": db.Excluded("time"), "integration_id": db.Excluded("integration_id")},
	)
	return err
}

func adjustStat(ctx context.Context, name string, month time.Time, integrationID int64, delta float64) error {
	_, err := db.Table("stats").UpsertSet(ctx,
		[]db.Values{{
			"name":  name,
			"value": delta,
			"time":  month,
			"integration_id": integrationID,
		}},
		[]string{"name"},
		db.Values{
			"value": db.Raw("stats.value + ?", db.Excluded("value")),
			"integration_id": db.Excluded("integration_id"),
		},
	)
	return err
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
