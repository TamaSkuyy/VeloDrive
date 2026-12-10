package files

import (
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
}

// Index lists files one page at a time. Without a folder_id the listing is the
// drive root, all lists every file the user owns, and mime keeps the category
// before the slash, so image keeps every image/* file.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[IndexFiles]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.File]().WhereEq("user_id", models.CurrentUser(r).ID)

	switch {
	case params.All:
	case params.FolderID > 0:
		query = query.WhereEq("folder_id", params.FolderID)
	default:
		query = query.WhereNull("folder_id")
	}

	if params.Q != "" {
		query = query.WhereLike("original_name", "%"+params.Q+"%", false)
	}

	if params.Mime != "" {
		query = query.Where("mime_type", "like", params.Mime+"/%")
	}

	files, err := query.OrderBy("original_name").OrderBy("id").Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(files)
}
