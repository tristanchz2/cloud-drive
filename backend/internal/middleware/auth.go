package middleware

import (
	"cloud-drive/internal/auth"
	"crypto/subtle"
	"net/http"
	"strings"
)

func extractBearer(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", false
	}
	scheme, rawToken, ok := strings.Cut(header, " ")
	if !ok || scheme != "Bearer" || strings.TrimSpace(rawToken) == "" {
		return "", false
	}
	return strings.TrimSpace(rawToken), true
}

func extractAPIKey(r *http.Request) string {
	if key := strings.TrimSpace(r.Header.Get("X-API-Key")); key != "" {
		return key
	}
	if header := r.Header.Get("Authorization"); header != "" {
		scheme, rawKey, ok := strings.Cut(header, " ")
		if ok && (strings.EqualFold(scheme, "ApiKey") || strings.EqualFold(scheme, "Bearer")) {
			return strings.TrimSpace(rawKey)
		}
	}
	return ""
}

func validAPIKey(provided, expected string) bool {
	if expected == "" || provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func JWT(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token string
			if raw, ok := extractBearer(r); ok {
				token = raw
			} else if r.Header.Get("Authorization") != "" {
				http.Error(w, "invalid token format", http.StatusUnauthorized)
				return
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

// APIKey authenticates machine-to-machine pipeline requests using PIPELINE_API_KEY.
func APIKey(expected string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if expected == "" {
				http.Error(w, "pipeline api key is not configured", http.StatusServiceUnavailable)
				return
			}
			if !validAPIKey(extractAPIKey(r), expected) {
				http.Error(w, "invalid api key", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// JWTOrAPIKey accepts either a valid user JWT or a valid PIPELINE_API_KEY.
func JWTOrAPIKey(secret, expectedAPIKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if providedKey := strings.TrimSpace(r.Header.Get("X-API-Key")); providedKey != "" {
				if validAPIKey(providedKey, expectedAPIKey) {
					next.ServeHTTP(w, r)
					return
				}
				http.Error(w, "invalid api key", http.StatusUnauthorized)
				return
			}

			if raw, ok := extractBearer(r); ok {
				if validAPIKey(raw, expectedAPIKey) {
					next.ServeHTTP(w, r)
					return
				}
				if _, err := auth.ParseToken(raw, secret); err == nil {
					next.ServeHTTP(w, r)
					return
				}
				http.Error(w, "invalid or expired token", http.StatusUnauthorized)
				return
			}

			if queryToken := strings.TrimSpace(r.URL.Query().Get("token")); queryToken != "" {
				if _, err := auth.ParseToken(queryToken, secret); err == nil {
					next.ServeHTTP(w, r)
					return
				}
				http.Error(w, "invalid or expired token", http.StatusUnauthorized)
				return
			}

			http.Error(w, "missing credentials", http.StatusUnauthorized)
		})
	}
}
