package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("uuidv7()"))
		table.Text("name")
		table.Text("email").Unique()
		table.TimestampTZ("email_verified_at").Nullable()
		table.Text("password")
		table.RememberToken()
		table.TimestampsTZ()
	})
}
