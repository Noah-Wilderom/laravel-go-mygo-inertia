package main

import (
	"log"
	"os"
	"path/filepath"

	desktop "github.com/Noah-Wilderom/laravel-mygo"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/bootstrap"
)

func main() {
	if len(os.Args) > 1 {
		laravel.Run(bootstrap.Options(nil))
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	root, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "LaravelMyGoInertia")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	env := config.ReadEnv(dir).With(map[string]string{"APP_BASE_PATH": dir})
	app, err := laravel.New(bootstrap.Options(env))
	if err != nil {
		return err
	}
	defer app.Close()
	if err := desktop.Updater.Init(updater.Options{}); err != nil {
		return err
	}
	return desktop.RunWebView(app, "/", mygo.WindowOptions{Width: 760, Height: 580, MinWidth: 520, MinHeight: 520})
}
