package middleware

import (
	"cloud-drive/internal/auth"
	"net/http"
	"strings"
)

func JWT(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				http.Error(w, "missing token", http.StatusUnauthorized)
				return
			}

			// header: Bearer <token>
			scheme, token, ok := strings.Cut(header, " ")
			if !ok || scheme != "Bearer" || strings.TrimSpace(token) == "" {
				http.Error(w, "invalid token format", http.StatusUnauthorized)
				return
			}

			if _, err := auth.ParseToken(token, secret); err != nil {
				http.Error(w, "invalid or expired token", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
