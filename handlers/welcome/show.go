package welcome

import (
	"github.com/egoist/mygo"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Welcome", inertia.Props{
		"name":           config.From(r).App.Name,
		"laravelVersion": laravel.Version,
		"mygoVersion":    mygo.Version,
	})
}
