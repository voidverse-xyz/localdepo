//go:build !embedded

package main

import "net/http"

func browserAssets() http.Handler {
	return http.FileServer(http.Dir("../ui/dist"))
}
