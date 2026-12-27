package migrations

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func addEndpointCRC32(ctx context.Context) error {
	if err := schema.Alter(ctx, "endpoints", func(table *schema.Blueprint) {
		table.String("crc32").Default("00000000")
	}); err != nil {
		return err
	}

	// Backfill existing endpoints through model.Save so the model hook
	// calculates the same canonical CRC32 value used for future writes.
	endpoints, err := model.Query[models.Endpoint]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range endpoints {
		if err := model.Save(ctx, &endpoints[i]); err != nil {
			return err
		}
	}

	return nil
}
