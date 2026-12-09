package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFilesTable(ctx context.Context) error {
	return schema.Create(ctx, "files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("folder_id").Nullable().Constrained().CascadeOnDelete()
		table.String("original_name")
		table.String("storage_key").Unique()
		table.String("mime_type")
		table.BigInteger("size")
		table.Timestamps()

		table.Index("user_id")
		table.Index("folder_id")
		table.Index("user_id", "folder_id")
	})
}
