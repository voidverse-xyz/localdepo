//go:build embedded

package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var frontend embed.FS

func browserAssets() http.Handler {
	files, err := fs.Sub(frontend, "static")
	if err != nil {
		panic(err)
	}
	return http.FileServerFS(files)
}
