package rest

import (
	"log"
	"net/http"

	"xm-company-service/internal/auth"
)

// AuthMiddleware returns a middleware that validates JWT tokens.
func AuthMiddleware(manager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Printf("[AUTH] Intercepting request: %s %s", r.Method, r.URL.Path)

			authHeader := r.Header.Get("Authorization")
			tokenStr, err := auth.ExtractToken(authHeader)
			if err != nil {
				log.Printf("[AUTH] Token extraction failed for %s: %v", r.RemoteAddr, err)
				http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
				return
			}

			claims, err := manager.Verify(tokenStr)
			if err != nil {
				log.Printf("[AUTH] Token verification failed for %s: %v", r.RemoteAddr, err)
				http.Error(w, "Unauthorized: invalid token", http.StatusUnauthorized)
				return
			}

			if sub, ok := claims["sub"]; ok {
				log.Printf("[AUTH] Successfully authenticated subject: %v", sub)
			} else {
				log.Printf("[AUTH] Successfully authenticated request (no sub claim)")
			}

			next.ServeHTTP(w, r)
		})
	}
}
