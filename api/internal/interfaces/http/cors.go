package httpapi

import "net/http"

// CORS returns middleware allowing the frontend (a separate origin —
// different port even in local dev, since the Go API and the
// SvelteKit app run as two separate processes) to call this API from
// the browser. Bearer-token auth (never cookies) means there's no
// CSRF-via-credentialed-cookie risk from a permissive origin, so
// allowedOrigin may safely be "*" for local/dev use; production
// deployments should pass the real frontend origin via config instead.
func CORS(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
