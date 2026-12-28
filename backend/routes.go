package main

import (
	"net/http"
	"os"
	"path/filepath"
)

func (cfg *config) routes() http.Handler {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("./build"))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(filepath.Join("./build", r.URL.Path)); err != nil {
			http.ServeFile(w, r, "./build/200.html")
			return
		}
		fs.ServeHTTP(w, r)
	})
	// mux.HandleFunc("GET /{$}", cfg.handlerHome)
	return mux
}
