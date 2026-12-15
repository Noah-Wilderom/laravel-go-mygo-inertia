package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/resources"
	"app/routes"
)

func Options(env *config.Env) laravel.Options {
	return laravel.Options{
		Env:       env,
		Configure: func(cfg *config.Config, env *config.Env) { cfg.App.Name = env.String("APP_NAME", "Laravel Go + MyGo") },
		Views:     resources.Views,
		Routes:    laravel.Routes{Bare: routes.Web},
	}
}
