package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/files"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		uploads := route.Limits(web.Limits{Uploads: files.MaxRequestBodyBytes})
		uploads.Post("/files", files.Store).Name("files.store")

		route.Get("/files/{file}", files.Show).Name("files.show")
		route.Delete("/files/{file}", files.Destroy).Name("files.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
