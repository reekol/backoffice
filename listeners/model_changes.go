package listeners

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/realtime"
)

func OnUserCreated(_ context.Context, _ model.Created[models.User]) error { realtime.Publish("users", "created"); return nil }
func OnUserUpdated(_ context.Context, _ model.Updated[models.User]) error { realtime.Publish("users", "updated"); return nil }
func OnUserDeleted(_ context.Context, _ model.Deleted[models.User]) error { realtime.Publish("users", "deleted"); return nil }

func OnGroupCreated(_ context.Context, _ model.Created[models.Group]) error { realtime.Publish("groups", "created"); return nil }
func OnGroupUpdated(_ context.Context, _ model.Updated[models.Group]) error { realtime.Publish("groups", "updated"); return nil }
func OnGroupDeleted(_ context.Context, _ model.Deleted[models.Group]) error { realtime.Publish("groups", "deleted"); return nil }

func OnStatsCreated(ctx context.Context, event model.Created[models.Stats]) error {
	if err := ensureInvoiceForStats(ctx, event.Model); err != nil {
		return err
	}
	realtime.Publish("stats", "created")
	return nil
}

func OnStatsUpdated(ctx context.Context, event model.Updated[models.Stats]) error {
	if err := ensureInvoiceForStats(ctx, event.Model); err != nil {
		return err
	}
	realtime.Publish("stats", "updated")
	return nil
}

func OnStatsDeleted(ctx context.Context, event model.Deleted[models.Stats]) error {
	stats := event.Model
	if stats.IntegrationID != nil && *stats.IntegrationID > 0 && !stats.Time.IsZero() {
		statDate := stats.Time.UTC()
		month := time.Date(statDate.Year(), statDate.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
		if err := refreshInvoiceStatsSnapshot(ctx, *stats.IntegrationID, month); err != nil {
			return err
		}
	}
	realtime.Publish("stats", "deleted")
	return nil
}

func OnIntegrationCreated(_ context.Context, _ model.Created[models.Integration]) error { realtime.Publish("integrations", "created"); return nil }
func OnIntegrationUpdated(_ context.Context, _ model.Updated[models.Integration]) error { realtime.Publish("integrations", "updated"); return nil }
func OnIntegrationDeleted(_ context.Context, _ model.Deleted[models.Integration]) error { realtime.Publish("integrations", "deleted"); return nil }

func OnEndpointCreated(_ context.Context, _ model.Created[models.Endpoint]) error { realtime.Publish("endpoints", "created"); return nil }
func OnEndpointUpdated(_ context.Context, _ model.Updated[models.Endpoint]) error { realtime.Publish("endpoints", "updated"); return nil }
func OnEndpointDeleted(_ context.Context, _ model.Deleted[models.Endpoint]) error { realtime.Publish("endpoints", "deleted"); return nil }
