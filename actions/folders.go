package actions

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/services"
)

// ErrFolderCycle reports a move that would put a folder inside itself or one
// of its descendants, which would detach that branch from the drive root.
var ErrFolderCycle = errors.New("folder cannot move inside itself")

// FindFolder returns the folder with key that belongs to userID, so another
// user's folder is indistinguishable from a missing one.
func FindFolder(ctx context.Context, userID int64, key any) (*models.Folder, error) {
	folder, err := model.Query[models.Folder]().WhereEq("user_id", userID).Find(ctx, key)
	if err != nil {
		return nil, err
	}

	return &folder, nil
}

// CreateFolder creates a folder for the authenticated user. A parent must
// belong to the same user.
func CreateFolder(ctx context.Context, name string, parentID *int64) (*models.Folder, error) {
	user := models.CurrentUser(ctx)

	if parentID != nil {
		if _, err := FindFolder(ctx, user.ID, *parentID); err != nil {
			return nil, err
		}
	}

	folder := models.Folder{UserID: user.ID, ParentID: parentID, Name: name}
	if err := model.Create(ctx, &folder); err != nil {
		return nil, err
	}

	return &folder, nil
}

// UpdateFolder renames and/or moves folder. A nil parent_id moves the folder
// back to the drive root, and a missing field keeps the current value.
func UpdateFolder(
	ctx context.Context,
	folder *models.Folder,
	name validation.Sometimes[string],
	parentID validation.Sometimes[*int64],
) (*models.Folder, error) {
	if parentID.Present && parentID.Value != nil {
		if err := checkMove(ctx, folder, *parentID.Value); err != nil {
			return nil, err
		}
	}

	if err := model.Update(ctx, folder, db.Values{"name": name, "parent_id": parentID}); err != nil {
		return nil, err
	}

	return folder, nil
}

// DeleteFolder deletes a folder, every folder beneath it, and the files they
// hold. Stored objects are deleted after the rows, so a storage failure leaves
// orphaned objects rather than records that point at missing bytes.
func DeleteFolder(ctx context.Context, folder *models.Folder) error {
	ids := []int64{folder.ID}
	frontier := []int64{folder.ID}
	for len(frontier) > 0 {
		children, err := model.Query[models.Folder]().
			WhereEq("user_id", folder.UserID).
			WhereIn("parent_id", frontier).
			Get(ctx)
		if err != nil {
			return err
		}

		frontier = nil
		for _, child := range children {
			ids = append(ids, child.ID)
			frontier = append(frontier, child.ID)
		}
	}

	files, err := model.Query[models.File]().
		WhereEq("user_id", folder.UserID).
		WhereIn("folder_id", ids).
		Get(ctx)
	if err != nil {
		return err
	}

	if err := model.Delete(ctx, folder); err != nil {
		return err
	}

	var failures []error
	for _, file := range files {
		if err := services.From(ctx).Files.Delete(ctx, file.StorageKey); err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}

// FolderTrail returns folder and its ancestors ordered from the drive root
// down to folder, so a page can render the path that led there.
func FolderTrail(ctx context.Context, folder *models.Folder) ([]models.Folder, error) {
	trail := []models.Folder{*folder}

	for current := folder; current.ParentID != nil; {
		parent, err := FindFolder(ctx, folder.UserID, *current.ParentID)
		if err != nil {
			return nil, err
		}

		trail = append(trail, *parent)
		current = parent
	}

	slices.Reverse(trail)

	return trail, nil
}

// checkMove rejects a new parent that would nest folder inside itself.
func checkMove(ctx context.Context, folder *models.Folder, parentID int64) error {
	parent, err := FindFolder(ctx, folder.UserID, parentID)
	if err != nil {
		return err
	}

	for {
		if parent.ID == folder.ID {
			return ErrFolderCycle
		}

		if parent.ParentID == nil {
			return nil
		}

		if parent, err = FindFolder(ctx, folder.UserID, *parent.ParentID); err != nil {
			return err
		}
	}
}
