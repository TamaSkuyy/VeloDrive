package actions

import (
	"context"
	"errors"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// maxOriginalNameLength matches the files.original_name column width.
const maxOriginalNameLength = 255

// StoreFile stores an upload for the authenticated user, optionally inside one
// of their folders, and records its metadata.
func StoreFile(ctx context.Context, upload *web.Upload, folderID *int64) (*models.File, error) {
	user := models.CurrentUser(ctx)

	if folderID != nil {
		if _, err := model.Query[models.Folder]().WhereEq("user_id", user.ID).Find(ctx, *folderID); err != nil {
			return nil, err
		}
	}

	key, err := services.From(ctx).Files.Put(ctx, upload)
	if err != nil {
		return nil, err
	}

	file := models.File{
		UserID:       user.ID,
		FolderID:     folderID,
		OriginalName: truncate(upload.Name),
		StorageKey:   key,
		MimeType:     upload.ContentType(),
		Size:         upload.Size,
	}
	if err := model.Create(ctx, &file); err != nil {
		return nil, errors.Join(err, services.From(ctx).Files.Delete(ctx, key))
	}

	return &file, nil
}

// DeleteFile removes a file's metadata and then its stored object. The object
// delete runs after the row delete so a storage failure leaves an orphaned
// object rather than a record that points at missing bytes.
func DeleteFile(ctx context.Context, file *models.File) error {
	if err := model.Delete(ctx, file); err != nil {
		return err
	}

	return services.From(ctx).Files.Delete(ctx, file.StorageKey)
}

// UpdateFile renames and/or moves a file. A nil folder_id moves the file to
// the root of its owner's drive, and a missing field keeps the current value.
func UpdateFile(
	ctx context.Context,
	file *models.File,
	name validation.Sometimes[string],
	folderID validation.Sometimes[*int64],
) (*models.File, error) {
	if folderID.Present && folderID.Value != nil {
		if _, err := FindFolder(ctx, file.UserID, *folderID.Value); err != nil {
			return nil, err
		}
	}

	if name.Present {
		name.Value = truncate(name.Value)
	}

	if err := model.Update(ctx, file, db.Values{"original_name": name, "folder_id": folderID}); err != nil {
		return nil, err
	}

	return file, nil
}

func truncate(name string) string {
	if utf8.RuneCountInString(name) <= maxOriginalNameLength {
		return name
	}

	return string([]rune(name)[:maxOriginalNameLength])
}
