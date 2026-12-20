package users

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// limit is the number of people the share dialog can show at once.
const limit = 5

// IndexUsers is the share-dialog people search.
type IndexUsers struct {
	Q string `json:"q"`
}

// person is the minimal profile the share dialog needs.
type person struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Index returns up to five other users whose name or email contains q, so the
// owner can pick a share recipient without knowing their user id.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[IndexUsers]()
	if err != nil {
		return web.Fail(err)
	}

	query := strings.TrimSpace(params.Q)
	if query == "" {
		return web.JSON([]person{})
	}

	pattern := models.LikeContains(query)
	found, err := model.Query[models.User]().
		WhereNe("id", models.CurrentUser(r).ID).
		WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		}).
		OrderBy("name").
		OrderBy("id").
		Limit(limit).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	people := make([]person, 0, len(found))
	for _, user := range found {
		people = append(people, person{ID: user.ID, Name: user.Name, Email: user.Email})
	}

	return web.JSON(people)
}
