package actions

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

var (
	// ErrShareGrantee is returned when a user share names a missing user or the
	// owner themselves.
	ErrShareGrantee = errors.New("shares: grantee must be another existing user")
	// ErrShareExists is returned when the grantee already has a share on the
	// target.
	ErrShareExists = errors.New("shares: grantee already has access")
	// ErrFolderLink is returned when a tokenized link is requested for a folder.
	ErrFolderLink = errors.New("shares: links can only point at files")
	// ErrShareNotFound is returned when no share matches a token.
	ErrShareNotFound = errors.New("shares: link not found")
	// ErrShareExpired is returned when a link's expiry has passed.
	ErrShareExpired = errors.New("shares: link has expired")
)

// ShareFile grants a user or anonymous link access to a file.
func ShareFile(ctx context.Context, file *models.File, granteeID *int64, role string, expiresAt *time.Time) (*models.Share, error) {
	return createShare(ctx, file.UserID, granteeID, role, expiresAt, &file.ID, nil)
}

// ShareFolder grants a user access to a folder. Folder links are rejected
// because anonymous folder browsing is not exposed.
func ShareFolder(ctx context.Context, folder *models.Folder, granteeID *int64, role string, expiresAt *time.Time) (*models.Share, error) {
	return createShare(ctx, folder.UserID, granteeID, role, expiresAt, nil, &folder.ID)
}

// DeleteShare revokes a share.
func DeleteShare(ctx context.Context, share *models.Share) error {
	return model.Delete(ctx, share)
}

// FindShareByToken resolves a public link to its share and file, refusing
// unknown, expired, and non-file tokens.
func FindShareByToken(ctx context.Context, token string) (*models.Share, *models.File, error) {
	shares, err := model.Query[models.Share]().WhereEq("token", token).With("user").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(shares) != 1 {
		return nil, nil, ErrShareNotFound
	}

	share := shares[0]
	if share.IsExpired(date.Now(ctx)) {
		return nil, nil, ErrShareExpired
	}
	if share.FileID == nil {
		return nil, nil, ErrShareNotFound
	}

	files, err := model.Query[models.File]().WhereEq("id", *share.FileID).Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(files) != 1 {
		return nil, nil, ErrShareNotFound
	}

	return &share, &files[0], nil
}

func createShare(ctx context.Context, ownerID int64, granteeID *int64, role string, expiresAt *time.Time, fileID, folderID *int64) (*models.Share, error) {
	if granteeID == nil && folderID != nil {
		return nil, ErrFolderLink
	}

	share := models.Share{
		UserID:    ownerID,
		FileID:    fileID,
		FolderID:  folderID,
		GranteeID: granteeID,
		Role:      role,
		ExpiresAt: expiresAt,
	}

	if granteeID != nil {
		if *granteeID == ownerID {
			return nil, ErrShareGrantee
		}

		users, err := model.Query[models.User]().WhereEq("id", *granteeID).Get(ctx)
		if err != nil {
			return nil, err
		}
		if len(users) != 1 {
			return nil, ErrShareGrantee
		}

		existing := models.ActiveShares(model.Query[models.Share]().
			WhereEq("user_id", ownerID).
			WhereEq("grantee_id", *granteeID), date.Now(ctx))
		if fileID != nil {
			existing = existing.WhereEq("file_id", *fileID)
		} else {
			existing = existing.WhereEq("folder_id", *folderID)
		}
		shares, err := existing.Get(ctx)
		if err != nil {
			return nil, err
		}
		if len(shares) > 0 {
			return nil, ErrShareExists
		}
	} else {
		token, err := newShareToken()
		if err != nil {
			return nil, err
		}
		share.Token = &token
	}

	if err := model.Create(ctx, &share); err != nil {
		return nil, err
	}

	return &share, nil
}

func newShareToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}
