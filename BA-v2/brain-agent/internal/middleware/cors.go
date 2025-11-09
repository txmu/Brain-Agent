package middleware

import (
	"net/http"
	"strings"
)

// CORS is a middleware that adds Cross-Origin Resource Sharing headers to responses.
// It supports multiple origins separated by commas in the configuration.
func CORS(allowedOrigins string) func(http.Handler) http.Handler {
	// Split the origins string into a slice for easier lookup
	origins := strings.Split(allowedOrigins, ",")
	
	// Create a map for fast lookup
	allowedMap := make(map[string]bool)
	for _, origin := range origins {
		trimmedOrigin := strings.TrimSpace(origin)
		if trimmedOrigin != "" {
			allowedMap[trimmedOrigin] = true
		}
	}
	// Also handle the wildcard case
	isWildcard := allowedOrigins == "*"

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestOrigin := r.Header.Get("Origin")

			// Determine the origin to allow
			var originToAllow string
			if isWildcard {
				originToAllow = "*"
			} else if allowedMap[requestOrigin] {
				originToAllow = requestOrigin
			}
			
			if originToAllow != "" {
				w.Header().Set("Access-Control-Allow-Origin", originToAllow)
				w.Header().Set("Vary", "Origin") // Advise caches that the response depends on the Origin header
			}

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
