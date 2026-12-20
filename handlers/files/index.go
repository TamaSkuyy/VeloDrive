package files

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// pageSize is the number of files on one listing page.
const pageSize = 20

// IndexFiles filters the user's files by location, name, and MIME category.
type IndexFiles struct {
	Q        string `json:"q"`
	FolderID int64  `json:"folder_id"`
	All      bool   `json:"all"`
	Mime     string `json:"mime"`
	Sort     string `json:"sort"`
}

// Index lists files one page at a time. Without a folder_id the listing is the
// drive root, all lists every file the user owns, folder_id lists a folder the
// user owns or was granted, and mime keeps the category before the slash, so
// image keeps every image/* file.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[IndexFiles]()
	if err != nil {
		return web.Fail(err)
	}

	if params.FolderID > 0 {
		folder, err := model.Find[models.Folder](r, params.FolderID)
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Authorize(r, models.ViewFolder(&folder)); err != nil {
			return web.Fail(err)
		}
	}

	query := model.Query[models.File]()

	switch {
	case params.All:
		query = query.WhereEq("user_id", models.CurrentUser(r).ID)
	case params.FolderID > 0:
		query = query.WhereEq("folder_id", params.FolderID)
	default:
		query = query.WhereEq("user_id", models.CurrentUser(r).ID).WhereNull("folder_id")
	}

	if params.Q != "" {
		query = query.WhereLike("original_name", models.LikeContains(params.Q), false)
	}

	if params.Mime != "" {
		query = query.Where("mime_type", "like", params.Mime+"/%")
	}

	if params.Sort == "recent" {
		query = query.OrderByDesc("updated_at").OrderByDesc("id")
	} else {
		query = query.OrderBy("original_name").OrderBy("id")
	}

	files, err := query.Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(files)
}
