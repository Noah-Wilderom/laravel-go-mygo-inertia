package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"

	"app/handlers/welcome"
	"app/resources"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Assets("app", resources.Build)
	route.Get("/", welcome.Show).Middleware(inertia.Middleware{})
}
