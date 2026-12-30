package listeners

import (
	"context"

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
	// Reload the persisted row instead of relying on the event's in-memory
	// model, which may not contain every field after a partial-column update.
	stats, err := model.Find[models.Stats](ctx, event.Model.ID)
	if err != nil {
		return err
	}
	if err := ensureInvoiceForStats(ctx, stats); err != nil {
		return err
	}
	realtime.Publish("stats", "updated")
	return nil
}

func OnStatsDeleted(_ context.Context, _ model.Deleted[models.Stats]) error {
	realtime.Publish("stats", "deleted")
	return nil
}

func OnIntegrationCreated(_ context.Context, _ model.Created[models.Integration]) error { realtime.Publish("integrations", "created"); return nil }
func OnIntegrationUpdated(_ context.Context, _ model.Updated[models.Integration]) error { realtime.Publish("integrations", "updated"); return nil }
func OnIntegrationDeleted(_ context.Context, _ model.Deleted[models.Integration]) error { realtime.Publish("integrations", "deleted"); return nil }

func OnEndpointCreated(_ context.Context, _ model.Created[models.Endpoint]) error { realtime.Publish("endpoints", "created"); return nil }
func OnEndpointUpdated(_ context.Context, _ model.Updated[models.Endpoint]) error { realtime.Publish("endpoints", "updated"); return nil }
func OnEndpointDeleted(_ context.Context, _ model.Deleted[models.Endpoint]) error { realtime.Publish("endpoints", "deleted"); return nil }
