package middleware

import (
	"context"
	"net/http"
	"strings"
)

func MockEntraAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		auth := r.Header.Get("Authorization")

		if strings.Contains(auth, "mock-user") {
			ctx := context.WithValue(r.Context(), "role", "user")
			ctx = context.WithValue(ctx, "userId", "u123")
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		if strings.Contains(auth, "mock-admin") {
			ctx := context.WithValue(r.Context(), "role", "admin")
			ctx = context.WithValue(ctx, "userId", "a999")
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	})
}
