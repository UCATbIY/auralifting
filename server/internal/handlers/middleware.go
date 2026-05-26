package handlers

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("Authorization")
			token = strings.TrimPrefix(token, "Bearer ")
			claims := &jwt.RegisteredClaims{}

			_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
				return []byte(os.Getenv("APP_SECRET")), nil
			})
			if err != nil {
				respondError(w, http.StatusBadRequest, "invalid authorization token")
				return
			}

			uid, err := strconv.ParseInt(claims.Subject, 10, 64)
			if err != nil {
				respondError(w, http.StatusInternalServerError, "internal server error")
				return
			}
			ctx := context.WithValue(r.Context(), "sso_user_id", uid)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
