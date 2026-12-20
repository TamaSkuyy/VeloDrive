package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type File struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	FolderID     *int64    `json:"folder_id"`
	OriginalName string    `json:"original_name"`
	StorageKey   string    `json:"-"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	User   *User   `json:"user,omitzero" model:"belongs_to"`
	Folder *Folder `json:"folder,omitzero" model:"belongs_to"`
}

// ViewFile grants the owner and anyone holding a share on the file, on a
// folder containing it, or on one of that folder's ancestors.
func ViewFile(file *File) auth.Ability[User] {
	return requiredFileRole(file, ShareRoleViewer)
}

// DeleteFile grants the owner and editors of the file.
func DeleteFile(file *File) auth.Ability[User] {
	return requiredFileRole(file, ShareRoleEditor)
}

// UpdateFile grants the owner and editors of the file.
func UpdateFile(file *File) auth.Ability[User] {
	return requiredFileRole(file, ShareRoleEditor)
}

// MoveFile grants moving file into target, where a nil target is the owner's
// drive root. Owners may move anywhere in their drive; shared editors only into
// folders they can edit themselves.
func MoveFile(file *File, target *Folder) auth.Ability[User] {
	return moveAbility(file.UserID, target)
}

// ShareFile grants only the owner the right to manage sharing for the file.
func ShareFile(file *File) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID == file.UserID {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

func requiredFileRole(file *File, required string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == file.UserID {
			return nil
		}

		role, err := fileShareRole(ctx, user.ID, file)
		if err != nil {
			return err
		}
		if roleAllows(role, required) {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}
