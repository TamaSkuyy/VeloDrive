package services

import (
	"context"
	"path"
	"strings"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// filesDirectory holds uploaded objects on the disk.
const filesDirectory = "files"

// Files stores and removes the binary objects behind file records. The
// database storage_key identifies an object; the user's filename never reaches
// the filesystem.
type Files struct{}

// Put writes an upload under a random storage key and returns that key.
func (Files) Put(ctx context.Context, upload *web.Upload) (string, error) {
	stored, err := upload.Store(ctx, storage.From(ctx), filesDirectory)
	if err != nil {
		return "", err
	}

	return strings.TrimPrefix(stored, filesDirectory+"/"), nil
}

// Delete removes the object stored for key. Deleting an object that is already
// gone succeeds.
func (Files) Delete(ctx context.Context, key string) error {
	return storage.From(ctx).Delete(ctx, path.Join(filesDirectory, key))
}

// Path returns the disk location of the object stored for key.
func (Files) Path(key string) string {
	return path.Join(filesDirectory, key)
}
