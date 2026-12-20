package drive

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// pageSize is the number of folders and files on one page.
const pageSize = 20

// breadcrumb names one folder in the path to the current folder.
type breadcrumb struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Index renders the drive root.
func Index(r *web.Request) *web.Response {
	return render(r, nil)
}

// Show renders one folder and the path that leads to it.
func Show(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.Folder](r, "folder")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewFolder(&folder)); err != nil {
		return web.Fail(err)
	}

	return render(r, &folder)
}

// Recent renders the user's most recently modified files.
func Recent(r *web.Request) *web.Response {
	files, err := model.Query[models.File]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		With("folder").
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Drive/Recent", inertia.Props{"files": files})
}

func render(r *web.Request, folder *models.Folder) *web.Response {
	page := r.Page(pageSize)

	fileQuery := model.Query[models.File]()
	folderQuery := model.Query[models.Folder]()
	crumbs := []breadcrumb{}
	title := "My Drive"

	if folder != nil {
		title = folder.Name
		fileQuery = fileQuery.WhereEq("folder_id", folder.ID)
		folderQuery = folderQuery.WhereEq("parent_id", folder.ID)

		if folder.UserID == models.CurrentUser(r).ID {
			trail, err := actions.FolderTrail(r, folder)
			if err != nil {
				return web.Fail(err)
			}
			for _, ancestor := range trail {
				crumbs = append(crumbs, breadcrumb{ID: ancestor.ID, Name: ancestor.Name})
			}
		} else {
			crumbs = append(crumbs, breadcrumb{ID: folder.ID, Name: folder.Name})
		}
	} else {
		owner := models.CurrentUser(r).ID
		fileQuery = fileQuery.WhereEq("user_id", owner).WhereNull("folder_id")
		folderQuery = folderQuery.WhereEq("user_id", owner).WhereNull("parent_id")
	}

	if r.URL.Query().Get("sort") == "recent" {
		fileQuery = fileQuery.OrderByDesc("updated_at").OrderByDesc("id")
	} else {
		fileQuery = fileQuery.OrderBy("original_name").OrderBy("id")
	}

	files, err := fileQuery.Paginate(r, page)
	if err != nil {
		return web.Fail(err)
	}

	folders, err := folderQuery.OrderBy("name").OrderBy("id").Paginate(r, page)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"title":       title,
		"folder":      nil,
		"breadcrumbs": crumbs,
		"files":       files,
		"folders":     folders,
	}
	if folder != nil {
		props["folder"] = folder
	}

	return inertia.Render("Drive/Index", props)
}
