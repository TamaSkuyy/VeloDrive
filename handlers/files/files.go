package files

import (
	"mime"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

const (
	// MaxUploadKB caps a single upload at 50 MiB. Upload size rules measure
	// kilobytes.
	MaxUploadKB = 51200

	// MaxRequestBodyBytes is the request body limit for uploads: the largest
	// allowed file plus room for multipart boundaries and form fields.
	MaxRequestBodyBytes = (MaxUploadKB + 1024) << 10
)

// allowedFileTypes is the set of file formats VeloDrive accepts. Mimes checks
// the format detected from the bytes, so a renamed executable is rejected.
var allowedFileTypes = []string{
	"jpg", "jpeg", "png", "gif", "webp", "bmp",
	"pdf", "txt", "csv", "md", "json",
	"doc", "docx", "xls", "xlsx", "ppt", "pptx",
	"zip", "mp3", "mp4",
}

// StoreFile is the upload form.
type StoreFile struct {
	File     *web.Upload `json:"file"`
	FolderID *int64      `json:"folder_id"`
}

func (f *StoreFile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Mimes(allowedFileTypes...), rule.Max(MaxUploadKB)),
	)
}

// Store handles a file upload.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreFile]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := actions.StoreFile(r, form.File, form.FolderID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(file)
}

// ShowFile selects how Show streams a file: inline for in-browser preview or
// attachment (the default) for a download.
type ShowFile struct {
	Inline bool `json:"inline"`
}

// Show streams a file for its owner or anyone it was shared with. The inline
// query flag serves the bytes inline for preview; access is authorized the same
// way for both modes.
func Show(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.File](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewFile(&file)); err != nil {
		return web.Fail(err)
	}

	params, err := r.Query[ShowFile]()
	if err != nil {
		return web.Fail(err)
	}

	path := services.From(r).Files.Path(file.StorageKey)
	if params.Inline {
		// DiskFile labels the inline response with the storage key; keep the
		// user-facing filename so the browser and PDF viewer show it instead.
		response := web.DiskFile(storage.From(r), path)
		response.WithHeader("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": file.OriginalName}))

		return response
	}

	return web.DiskDownload(storage.From(r), path, file.OriginalName)
}

// Destroy deletes a file and its stored object.
func Destroy(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.File](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteFile(&file)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteFile(r, &file); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// UpdateFile is the rename and/or move form. A null folder_id moves the file to
// the root of its owner's drive, and a missing field keeps the current value.
type UpdateFile struct {
	OriginalName validation.Sometimes[string] `json:"original_name"`
	FolderID     validation.Sometimes[*int64] `json:"folder_id"`
}

func (f *UpdateFile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OriginalName, rule.Required, rule.Max(255)),
	)
}

// Update renames or moves a file.
func Update(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.File](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateFile(&file)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateFile]()
	if err != nil {
		return web.Fail(err)
	}

	if form.FolderID.Present {
		var target *models.Folder
		if form.FolderID.Value != nil {
			found, err := actions.FindFolder(r, file.UserID, *form.FolderID.Value)
			if err != nil {
				return web.Fail(err)
			}
			target = found
		}
		if err := auth.Authorize(r, models.MoveFile(&file, target)); err != nil {
			return web.Fail(err)
		}
	}

	updated, err := actions.UpdateFile(r, &file, form.OriginalName, form.FolderID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(updated)
}
