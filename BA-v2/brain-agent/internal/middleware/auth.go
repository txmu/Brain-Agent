package middleware

import (
	"crypto/subtle" // 导入subtle包
	"net/http"
	"strings"
)

// APIKeyAuth is a middleware that checks for a valid API key in the Authorization header.
// It uses a constant-time comparison to prevent timing attacks.
func APIKeyAuth(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "Unauthorized: Missing or invalid token format", http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			
			// Constant-time comparison to mitigate timing attacks.
			// subtle.ConstantTimeCompare returns 1 if the slices are equal, 0 otherwise.
			// Both slices must have the same length for it to be secure.
			apiKeyBytes := []byte(apiKey)
			tokenBytes := []byte(token)

			// 确保比较的长度相同，以避免泄露长度信息
			if len(apiKeyBytes) != len(tokenBytes) {
				http.Error(w, "Unauthorized: Invalid API key", http.StatusUnauthorized)
				return
			}

			// 进行恒定时间比较
			if subtle.ConstantTimeCompare(apiKeyBytes, tokenBytes) != 1 {
				http.Error(w, "Unauthorized: Invalid API key", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
