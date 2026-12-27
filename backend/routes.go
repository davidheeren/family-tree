package main

import (
	"net/http"
)

func (cfg *config) routes() http.Handler {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("./build"))
	mux.Handle("GET /", fs)
	// mux.HandleFunc("GET /{$}", cfg.handlerHome)
	return mux
}
