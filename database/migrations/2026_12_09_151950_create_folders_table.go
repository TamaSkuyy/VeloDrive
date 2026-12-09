package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFoldersTable(ctx context.Context) error {
	return schema.Create(ctx, "folders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("folders").CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Index("user_id")
		table.Index("parent_id")
		table.Index("user_id", "parent_id")
	})
}
