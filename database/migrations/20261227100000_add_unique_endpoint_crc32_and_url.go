package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUniqueEndpointCRC32AndURL(ctx context.Context) error {
	return schema.Alter(ctx, "endpoints", func(table *schema.Blueprint) {
		table.Unique("crc32")
		table.Unique("url")
	})
}
