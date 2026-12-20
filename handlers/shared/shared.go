package shared

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// pageSize is the number of shares on one page.
const pageSize = 20

// Index renders the items other people shared with the authenticated user.
func Index(r *web.Request) *web.Response {
	now := date.Now(r)
	shares, err := models.ActiveShares(
		model.Query[models.Share]().WhereEq("grantee_id", models.CurrentUser(r).ID),
		now,
	).
		With("user").
		With("file").
		With("folder").
		OrderBy("id").
		Paginate(r, r.Page(pageSize))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Shared/Index", inertia.Props{"shares": shares})
}
