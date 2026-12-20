package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

// Share role levels. An editor may change the shared item; a viewer may only
// read it.
const (
	ShareRoleViewer = "viewer"
	ShareRoleEditor = "editor"
)

// maxFolderDepth bounds parent-chain walks for folders that were moved into
// their own subtree before cycle checks existed.
const maxFolderDepth = 256

// Share grants another user or anonymous link holders access to one file or
// folder. Exactly one of FileID/FolderID and exactly one of GranteeID/Token is
// set; the database enforces both invariants with check constraints.
type Share struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	FileID    *int64     `json:"file_id"`
	FolderID  *int64     `json:"folder_id"`
	GranteeID *int64     `json:"grantee_id"`
	Token     *string    `json:"token"`
	Role      string     `json:"role"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	User    *User   `json:"user,omitzero" model:"belongs_to"`
	Grantee *User   `json:"grantee,omitzero" model:"belongs_to"`
	File    *File   `json:"file,omitzero" model:"belongs_to"`
	Folder  *Folder `json:"folder,omitzero" model:"belongs_to"`
}

// IsExpired reports whether the share's expiry has passed.
func (s Share) IsExpired(now time.Time) bool {
	return s.ExpiresAt != nil && !s.ExpiresAt.After(now)
}

// ManageShare grants the share's owner control over the share itself.
func ManageShare(share *Share) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID == share.UserID {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

// moveAbility lets an owner move a resource anywhere in their drive and lets a
// share editor move it only into a folder they can edit themselves. A nil
// target is the owner's drive root, which only the owner may move into.
func moveAbility(ownerID int64, target *Folder) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == ownerID {
			if target == nil || target.UserID == ownerID {
				return nil
			}

			return auth.DenyAsNotFound()
		}
		if target == nil {
			return auth.Deny("Only the owner can move items to the drive root.")
		}
		if target.UserID != ownerID {
			return auth.DenyAsNotFound()
		}

		role, err := folderShareRole(ctx, user.ID, target)
		if err != nil {
			return err
		}
		if roleAllows(role, ShareRoleEditor) {
			return nil
		}

		return auth.Deny("You can only move items into folders you can edit.")
	}
}

// ActiveShares narrows a share query to shares that have not expired at now.
func ActiveShares(q *model.Builder[Share], now time.Time) *model.Builder[Share] {
	return q.WhereGroup(func(q *model.Builder[Share]) *model.Builder[Share] {
		return q.WhereNull("expires_at").OrWhereGt("expires_at", now)
	})
}

// strongestRole returns the highest role among unexpired shares, or "" when
// none apply.
func strongestRole(shares []Share, now time.Time) string {
	role := ""
	for _, share := range shares {
		if share.IsExpired(now) {
			continue
		}
		if share.Role == ShareRoleEditor {
			return ShareRoleEditor
		}
		if share.Role == ShareRoleViewer {
			role = ShareRoleViewer
		}
	}

	return role
}

// roleAllows reports whether role satisfies the required role, with editors
// satisfying every requirement.
func roleAllows(role, required string) bool {
	return role == ShareRoleEditor || (role == ShareRoleViewer && required == ShareRoleViewer)
}

// ancestorFolderIDs returns the folder's id followed by its ancestors, nearest
// first.
func ancestorFolderIDs(ctx context.Context, folderID *int64) ([]int64, error) {
	var ids []int64
	for id := folderID; id != nil && len(ids) < maxFolderDepth; {
		ids = append(ids, *id)

		folder, err := model.Query[Folder]().Find(ctx, *id)
		if err != nil {
			return nil, err
		}
		id = folder.ParentID
	}

	return ids, nil
}

// fileShareRole returns the role the user holds on the file through a direct
// share or a share on a folder containing it.
func fileShareRole(ctx context.Context, userID int64, file *File) (string, error) {
	now := date.Now(ctx)
	direct, err := model.Query[Share]().
		WhereEq("grantee_id", userID).
		WhereEq("file_id", file.ID).
		Get(ctx)
	if err != nil {
		return "", err
	}
	if role := strongestRole(direct, now); role == ShareRoleEditor {
		return role, nil
	}

	ids, err := ancestorFolderIDs(ctx, file.FolderID)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return strongestRole(direct, now), nil
	}

	inherited, err := model.Query[Share]().
		WhereEq("grantee_id", userID).
		WhereIn("folder_id", ids).
		Get(ctx)
	if err != nil {
		return "", err
	}

	return strongestRole(append(direct, inherited...), now), nil
}

// folderShareRole returns the role the user holds on the folder through a share
// on it or one of its ancestors.
func folderShareRole(ctx context.Context, userID int64, folder *Folder) (string, error) {
	ids, err := ancestorFolderIDs(ctx, &folder.ID)
	if err != nil {
		return "", err
	}

	shares, err := model.Query[Share]().
		WhereEq("grantee_id", userID).
		WhereIn("folder_id", ids).
		Get(ctx)
	if err != nil {
		return "", err
	}

	return strongestRole(shares, date.Now(ctx)), nil
}
