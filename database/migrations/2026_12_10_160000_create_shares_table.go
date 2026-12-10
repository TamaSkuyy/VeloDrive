package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSharesTable(ctx context.Context) error {
	return schema.Create(ctx, "shares", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("file_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("folder_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("grantee_id").Nullable().References("users", "id").CascadeOnDelete()
		table.String("token").Nullable().Unique()
		table.String("role")
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Check("shares_target_check", "(file_id IS NOT NULL) <> (folder_id IS NOT NULL)")
		table.Check("shares_grantee_check", "(grantee_id IS NOT NULL) <> (token IS NOT NULL)")

		table.Index("user_id")
		table.Index("file_id")
		table.Index("folder_id")
		table.Index("grantee_id")
	})
}
