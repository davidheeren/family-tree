package main

import (
	"crypto/subtle"
	"net/http"
)

// requireToken lets a request through if it has the token cookie.
// A ?token= in the URL sets that cookie, then redirects to the same URL without it.
// Everything else gets a 404, so the site looks like it isn't there.
func (cfg *config) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Has("token") {
			if !cfg.validToken(q.Get("token")) {
				http.NotFound(w, r)
				return
			}
			http.SetCookie(w, &http.Cookie{
				Name:     "token",
				Value:    cfg.token,
				Path:     "/",
				MaxAge:   365 * 24 * 60 * 60, // a year
				SameSite: http.SameSiteLaxMode,
			})
			q.Del("token")
			u := *r.URL
			u.RawQuery = q.Encode()
			http.Redirect(w, r, u.String(), http.StatusSeeOther)
			return
		}
		if c, err := r.Cookie("token"); err == nil && cfg.validToken(c.Value) {
			next.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
}

func (cfg *config) validToken(t string) bool {
	return subtle.ConstantTimeCompare([]byte(t), []byte(cfg.token)) == 1
}
