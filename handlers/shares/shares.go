package shares

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

// pageSize is the number of shares on one listing page.
const pageSize = 20

// StoreShare is the share-creation form. Omitting grantee_id creates a
// tokenized link instead of a user share.
type StoreShare struct {
	ResourceType string                       `json:"resource_type"`
	ResourceID   int64                        `json:"resource_id"`
	GranteeID    *int64                       `json:"grantee_id"`
	Role         validation.Sometimes[string] `json:"role"`
	ExpiresAt    *time.Time                   `json:"expires_at"`
}

func (f *StoreShare) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ResourceType, rule.Required, rule.In("file", "folder")),
		rule.Field(&f.ResourceID, rule.Required, rule.Min(1)),
		rule.Field(&f.Role, rule.In("viewer", "editor")),
	)
}

// Store creates a user share or a tokenized link for one of the user's files or
// folders.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreShare]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.ShareRoleViewer
	if form.Role.Present {
		role = form.Role.Value
	}

	if form.ExpiresAt != nil && !form.ExpiresAt.After(date.Now(r)) {
		return web.Invalid("expires_at", "The expiry must be a future time.")
	}
	if form.GranteeID == nil && role != models.ShareRoleViewer {
		return web.Invalid("role", "Link shares can only grant view access.")
	}

	var share *models.Share
	switch form.ResourceType {
	case "file":
		file, err := model.Find[models.File](r, form.ResourceID)
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Authorize(r, models.ShareFile(&file)); err != nil {
			return web.Fail(err)
		}

		share, err = actions.ShareFile(r, &file, form.GranteeID, role, form.ExpiresAt)
		if err != nil {
			return shareError(err)
		}
	case "folder":
		folder, err := model.Find[models.Folder](r, form.ResourceID)
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Authorize(r, models.ShareFolder(&folder)); err != nil {
			return web.Fail(err)
		}

		share, err = actions.ShareFolder(r, &folder, form.GranteeID, role, form.ExpiresAt)
		if err != nil {
			return shareError(err)
		}
	}

	return web.Created(share)
}

// IndexShares lists the shares the user received, or the ones they created when
// owner=true.
type IndexShares struct {
	Owner bool `json:"owner"`
}

// Index lists the unexpired shares the authenticated user received, or the
// shares they created.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[IndexShares]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Share]()
	if params.Owner {
		query = query.
			WhereEq("user_id", models.CurrentUser(r).ID).
			With("grantee").
			With("file").
			With("folder")
	} else {
		now := date.Now(r)
		query = models.ActiveShares(query.WhereEq("grantee_id", models.CurrentUser(r).ID), now).With("user")
	}

	shares, err := query.
		OrderBy("id").
		Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(shares)
}

// Destroy revokes a share the authenticated user created.
func Destroy(r *web.Request) *web.Response {
	share, err := model.FromRoute[models.Share](r, "share")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageShare(&share)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteShare(r, &share); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// publicFile is the file metadata a link holder may see.
type publicFile struct {
	ID           int64     `json:"id"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
}

// publicOwner names the person who created the share link.
type publicOwner struct {
	Name string `json:"name"`
}

// PublicShow renders the page behind a share link.
func PublicShow(r *web.Request) *web.Response {
	share, file, err := actions.FindShareByToken(r, r.PathValue("token"))
	if errors.Is(err, actions.ErrShareNotFound) || errors.Is(err, actions.ErrShareExpired) {
		return inertia.Render("Public/Share", inertia.Props{
			"expired": true,
		})
	}
	if err != nil {
		return web.Fail(err)
	}

	owner := ""
	if share.User != nil {
		owner = share.User.Name
	}

	return inertia.Render("Public/Share", inertia.Props{
		"expired":   false,
		"token":     r.PathValue("token"),
		"expiresAt": share.ExpiresAt,
		"owner":     publicOwner{Name: owner},
		"file": publicFile{
			ID:           file.ID,
			OriginalName: file.OriginalName,
			MimeType:     file.MimeType,
			Size:         file.Size,
			CreatedAt:    file.CreatedAt,
		},
	})
}

// PublicDownload streams the file behind a share link.
func PublicDownload(r *web.Request) *web.Response {
	_, file, err := actions.FindShareByToken(r, r.PathValue("token"))
	if err != nil {
		return publicError(err)
	}

	return web.DiskDownload(storage.From(r), services.From(r).Files.Path(file.StorageKey), file.OriginalName)
}

func shareError(err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrShareGrantee):
		return web.Invalid("grantee_id", "The grantee must be an existing user other than yourself.")
	case errors.Is(err, actions.ErrShareExists):
		return web.Invalid("grantee_id", "This user already has access to the resource.")
	case errors.Is(err, actions.ErrFolderLink):
		return web.Invalid("resource_type", "Links can only be created for files.")
	default:
		return web.Fail(err)
	}
}

func publicError(err error) *web.Response {
	if errors.Is(err, actions.ErrShareNotFound) || errors.Is(err, actions.ErrShareExpired) {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}
