package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "sessions", func(table *schema.Blueprint) {
		table.Text("id").Primary()
		table.UUID("user_id").Nullable().Index()
		table.Text("ip_address").Nullable()
		table.Text("user_agent").Nullable()
		table.Text("payload")
		table.TimestampTZ("last_activity").Index()
	})
}
