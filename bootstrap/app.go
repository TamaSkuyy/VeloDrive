package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if cfg.App.Env == config.Production {
				m.Proxies = []string{"127.0.0.1/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}
			}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// storageLimit is the drive quota shown in the sidebar, in bytes.
const storageLimit = 15 << 30

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	used := int64(0)
	sharedCount := 0
	if user != nil {
		var err error
		used, err = model.Query[models.File]().WhereEq("user_id", user.ID).Sum[int64](r, "size")
		if err != nil {
			return nil, err
		}

		sharedCount, err = model.Query[models.Share]().
			WhereEq("grantee_id", user.ID).
			WhereGroup(func(q *model.Builder[models.Share]) *model.Builder[models.Share] {
				return q.WhereNull("expires_at").OrWhereGt("expires_at", date.Now(r))
			}).
			Count(r)
		if err != nil {
			return nil, err
		}
	}

	return inertia.Props{
		"name":        config.From(r).App.Name,
		"status":      r.Session().Get("status"),
		"auth.user":   user,
		"storage":     inertia.Props{"used": used, "limit": storageLimit},
		"sharedCount": sharedCount,
	}, nil
}
