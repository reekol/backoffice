package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequestEndpointCRC32(ctx context.Context) error {
	return schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.String("endpoint_crc32").Default("00000000")
	})
}
