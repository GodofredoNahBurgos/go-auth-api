package auth

import (
	"context"
	"net/http"
	"strings"

	appjwt "github.com/godofredonahburgos/go-auth-api/pkg/jwt"
)

type contextKey string

const userIDKey = contextKey("userID")

func JWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")
		userID, err := appjwt.Verify(token)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserID(r *http.Request) int64 {
	return r.Context().Value(userIDKey).(int64)
}
