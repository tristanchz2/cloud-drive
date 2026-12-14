package middleware

import (
	"cloud-drive/internal/auth"
	"net/http"
	"strings"
)

func JWT(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token string
			if header := r.Header.Get("Authorization"); header != "" {
				// header: Bearer <token>
				scheme, rawToken, ok := strings.Cut(header, " ")
				if !ok || scheme != "Bearer" || strings.TrimSpace(rawToken) == "" {
					http.Error(w, "invalid token format", http.StatusUnauthorized)
					return
				}
				token = rawToken
			} else if queryToken := strings.TrimSpace(r.URL.Query().Get("token")); queryToken != "" {
				token = queryToken
			} else {
				http.Error(w, "missing token", http.StatusUnauthorized)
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
