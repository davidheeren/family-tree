package main

import "net/http"

func (cfg *config) handlerHome(w http.ResponseWriter, r *http.Request) {
	cfg.logger.Info("Home")
	w.Write([]byte("Hello World"))
}
