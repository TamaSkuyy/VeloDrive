package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/files"
	"app/handlers/folders"
	"app/handlers/shares"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		uploads := route.Limits(web.Limits{Uploads: files.MaxRequestBodyBytes})
		uploads.Post("/files", files.Store).Name("files.store")

		route.Get("/files", files.Index).Name("files.index")
		route.Get("/files/{file}", files.Show).Name("files.show")
		route.Delete("/files/{file}", files.Destroy).Name("files.destroy")

		route.Post("/folders", folders.Store).Name("folders.store")
		route.Get("/folders", folders.Index).Name("folders.index")
		route.Get("/folders/{folder}", folders.Show).Name("folders.show")
		route.Patch("/folders/{folder}", folders.Update).Name("folders.update")
		route.Delete("/folders/{folder}", folders.Destroy).Name("folders.destroy")

		route.Post("/shares", shares.Store).Name("shares.store")
		route.Get("/shared", shares.Index).Name("shared.index")
		route.Delete("/shares/{share}", shares.Destroy).Name("shares.destroy")
	})

	route.Get("/shared/{token}", shares.PublicShow).
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("shared-links")).
		Name("shared.show")
	route.Get("/shared/{token}/download", shares.PublicDownload).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("shared-downloads")).
		Name("shared.download")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
