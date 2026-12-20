package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Folder struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ParentID  *int64    `json:"parent_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User     *User    `json:"user,omitzero" model:"belongs_to"`
	Parent   *Folder  `json:"parent,omitzero" model:"belongs_to,foreign_key=parent_id"`
	Children []Folder `json:"children,omitzero" model:"has_many,foreign_key=parent_id"`
	Files    []File   `json:"files,omitzero" model:"has_many"`
}

// ViewFolder grants the owner and anyone holding a share on the folder or one
// of its ancestors.
func ViewFolder(folder *Folder) auth.Ability[User] {
	return requiredFolderRole(folder, ShareRoleViewer)
}

// UpdateFolder grants the owner and editors of the folder.
func UpdateFolder(folder *Folder) auth.Ability[User] {
	return requiredFolderRole(folder, ShareRoleEditor)
}

// MoveFolder grants moving folder into target, where a nil target is the
// owner's drive root. Owners may move anywhere in their drive; shared editors
// only into folders they can edit themselves.
func MoveFolder(folder *Folder, target *Folder) auth.Ability[User] {
	return moveAbility(folder.UserID, target)
}

// DeleteFolder grants the owner and editors of the folder.
func DeleteFolder(folder *Folder) auth.Ability[User] {
	return requiredFolderRole(folder, ShareRoleEditor)
}

// ShareFolder grants only the owner the right to manage sharing for the folder.
func ShareFolder(folder *Folder) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID == folder.UserID {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

func requiredFolderRole(folder *Folder, required string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == folder.UserID {
			return nil
		}

		role, err := folderShareRole(ctx, user.ID, folder)
		if err != nil {
			return err
		}
		if roleAllows(role, required) {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}
