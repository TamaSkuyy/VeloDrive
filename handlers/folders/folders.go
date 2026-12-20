package folders

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// pageSize is the number of folders on one listing page.
const pageSize = 20

// StoreFolder is the create-folder form.
type StoreFolder struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

func (f *StoreFolder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// UpdateFolder is the rename and/or move form. A missing field keeps its
// current value, and a null parent_id moves the folder to the drive root.
type UpdateFolder struct {
	Name     validation.Sometimes[string] `json:"name"`
	ParentID validation.Sometimes[*int64] `json:"parent_id"`
}

func (f *UpdateFolder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// IndexFolders filters the user's folders by location and name.
type IndexFolders struct {
	Q        string `json:"q"`
	ParentID int64  `json:"parent_id"`
	All      bool   `json:"all"`
}

// breadcrumb names one folder in the path to the current folder.
type breadcrumb struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// folderDetail is the folder a page shows together with its path.
type folderDetail struct {
	Folder      models.Folder `json:"folder"`
	Breadcrumbs []breadcrumb  `json:"breadcrumbs"`
}

// Store creates a folder for the authenticated user.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreFolder]()
	if err != nil {
		return web.Fail(err)
	}

	folder, err := actions.CreateFolder(r, form.Name, form.ParentID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(folder)
}

// Index lists folders one page at a time. Without a parent_id the listing is
// the drive root, parent_id lists a folder the user owns or was granted, and
// all lists every folder the user owns.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[IndexFolders]()
	if err != nil {
		return web.Fail(err)
	}

	if params.ParentID > 0 {
		parent, err := model.Find[models.Folder](r, params.ParentID)
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Authorize(r, models.ViewFolder(&parent)); err != nil {
			return web.Fail(err)
		}
	}

	query := model.Query[models.Folder]()

	switch {
	case params.All:
		query = query.WhereEq("user_id", models.CurrentUser(r).ID)
	case params.ParentID > 0:
		query = query.WhereEq("parent_id", params.ParentID)
	default:
		query = query.WhereEq("user_id", models.CurrentUser(r).ID).WhereNull("parent_id")
	}

	if params.Q != "" {
		query = query.WhereLike("name", models.LikeContains(params.Q), false)
	}

	folders, err := query.OrderBy("name").OrderBy("id").Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(folders)
}

// Show returns a folder with the breadcrumbs that lead to it.
func Show(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.Folder](r, "folder")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewFolder(&folder)); err != nil {
		return web.Fail(err)
	}

	crumbs := []breadcrumb{{ID: folder.ID, Name: folder.Name}}
	if folder.UserID == models.CurrentUser(r).ID {
		trail, err := actions.FolderTrail(r, &folder)
		if err != nil {
			return web.Fail(err)
		}
		crumbs = make([]breadcrumb, 0, len(trail))
		for _, ancestor := range trail {
			crumbs = append(crumbs, breadcrumb{ID: ancestor.ID, Name: ancestor.Name})
		}
	}

	return web.JSON(folderDetail{Folder: folder, Breadcrumbs: crumbs})
}

// Update renames or moves a folder.
func Update(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.Folder](r, "folder")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateFolder(&folder)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateFolder]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ParentID.Present {
		var target *models.Folder
		if form.ParentID.Value != nil {
			found, err := actions.FindFolder(r, folder.UserID, *form.ParentID.Value)
			if err != nil {
				return web.Fail(err)
			}
			target = found
		}
		if err := auth.Authorize(r, models.MoveFolder(&folder, target)); err != nil {
			return web.Fail(err)
		}
	}

	updated, err := actions.UpdateFolder(r, &folder, form.Name, form.ParentID)
	if errors.Is(err, actions.ErrFolderCycle) {
		return web.Invalid("parent_id", "A folder can't be moved inside itself or one of its descendants.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(updated)
}

// Destroy deletes a folder, everything under it, and the stored objects of the
// files it held.
func Destroy(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.Folder](r, "folder")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteFolder(&folder)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteFolder(r, &folder); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
