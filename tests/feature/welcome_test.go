package feature_test

import (
	"testing"

	"github.com/egoist/mygo"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func TestWelcome(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(nil), laraveltest.Env(map[string]string{"APP_NAME": "Test app"}))
	client.Get("/").AssertOK().AssertSee("/vendor/app/app.js").AssertSee("/vendor/app/app.css").
		AssertInertia("Welcome").AssertProp("name", "Test app")
	client.Get("/vendor/app/app.js").AssertOK()
	client.Get("/vendor/app/app.css").AssertOK()

	client.WithHeader("X-Inertia", "true").Get("/").AssertOK().AssertHeader("X-Inertia", "true").
		AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version).AssertProp("mygoVersion", mygo.Version)
}
