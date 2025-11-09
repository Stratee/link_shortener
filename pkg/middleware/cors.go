package middleware

import (
	"net/http"
)

func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return 
		}
		header := w.Header()
		header.Set("Access-Control-Allow-Origin", origin)
		next.ServeHTTP(w, r)
	})
}