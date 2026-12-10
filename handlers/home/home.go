package home

import (
	"go.laravel.com/web"

	"app/models"
)

// Index sends people to their drive, or to the login form when they are guests.
func Index(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.RedirectRoute("dashboard")
	}

	return web.RedirectRoute("login")
}
