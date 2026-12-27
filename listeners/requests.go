package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/model"

	"app/models"
)

// OnRequestCreate runs after a Request model has been created.
func OnRequestCreate(_ context.Context, event model.Created[models.Request]) error {
	slog.Info("request created", "id", event.Model.ID, "ulid", event.Model.ULID, "type", event.Model.Type, "status", event.Model.Status, "engine_id", event.Model.EngineID)
	return nil
}

// OnRequestUpdate runs after a Request model has been updated.
func OnRequestUpdate(_ context.Context, event model.Updated[models.Request]) error {
	slog.Info("request updated", "id", event.Model.ID, "ulid", event.Model.ULID, "type", event.Model.Type, "status", event.Model.Status, "engine_id", event.Model.EngineID)
	return nil
}

// OnRequestDelete runs after a Request model has been deleted.
func OnRequestDelete(_ context.Context, event model.Deleted[models.Request]) error {
	slog.Info("request deleted", "id", event.Model.ID, "ulid", event.Model.ULID, "type", event.Model.Type, "status", event.Model.Status, "engine_id", event.Model.EngineID)
	return nil
}
