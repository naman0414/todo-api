package middleware

import (
	"context"
	"net/http"
	"strings"

	"todo-api/auth"
)

type userIDContextKey struct{}

// WithUserID injects a user ID into a context (useful for handlers and unit tests)
func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, userIDContextKey{}, userID)
}

// RequireAuth validates the JWT token and adds user_id to the request context
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"authorization header required"}`))
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"authorization header format must be 'Bearer <token>'"}`))
			return
		}

		claims, err := auth.ValidateToken(parts[1])
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"invalid or expired token"}`))
			return
		}

		next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), claims.UserID)))
	})
}

// GetUserID extracts the user ID injected by RequireAuth
func GetUserID(ctx context.Context) (int64, bool) {
	val := ctx.Value(userIDContextKey{})
	if val == nil {
		return 0, false
	}
	id, ok := val.(int64)
	return id, ok
}