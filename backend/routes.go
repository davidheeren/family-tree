package main

import (
	"net/http"

)

func (cfg *config) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", cfg.handlerHome)
	return mux
}
