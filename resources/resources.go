package resources

import (
	"embed"
	"io/fs"
)

//go:embed views build/app.css build/app.js
var files embed.FS

var Views, _ = fs.Sub(files, "views")
var Build, _ = fs.Sub(files, "build")
