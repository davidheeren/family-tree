package main

import (
	"net/http"
	"os"
	"path/filepath"
)

func (cfg *config) routes() http.Handler {
	mux := http.NewServeMux()

	dataFs := http.FileServer(http.Dir(cfg.dataPath))
	mux.Handle("GET /data/", http.StripPrefix("/data", dataFs))
	thumbFs := http.FileServer(http.Dir(cfg.thumbPath))
	mux.Handle("GET /thumbs/", http.StripPrefix("/thumbs", thumbFs))
	mux.HandleFunc("GET /api/people", cfg.handlerPeople)
	mux.HandleFunc("GET /api/people/{id}", cfg.handlerPerson)

	buildFs := http.FileServer(http.Dir("./build"))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(filepath.Join("./build", r.URL.Path)); err != nil {
			http.ServeFile(w, r, "./build/200.html")
			return
		}
		buildFs.ServeHTTP(w, r)
	})

	return cfg.requireToken(mux)
}
