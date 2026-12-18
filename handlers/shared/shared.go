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
	shares, err := model.Query[models.Share]().
		WhereEq("grantee_id", models.CurrentUser(r).ID).
		WhereGroup(func(q *model.Builder[models.Share]) *model.Builder[models.Share] {
			return q.WhereNull("expires_at").OrWhereGt("expires_at", now)
		}).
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
