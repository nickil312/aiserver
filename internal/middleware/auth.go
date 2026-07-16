package middleware

import (
	"context"
	"net/http"
	"strings"

	"aiserver/internal/utils"
)

type contextKey string

const (
	UserIDContextKey contextKey = "userID"
	RoleContextKey   contextKey = "role"
)

// JWTAuth проверяет заголовок Authorization: Bearer <token>,
// достаёт userID и role из токена и кладёт их в контекст запроса
func JWTAuth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeUnauthorized(w, "заголовок Authorization отсутствует")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				writeUnauthorized(w, "ожидается формат: Bearer <token>")
				return
			}

			claims, err := utils.ParseToken(parts[1], jwtSecret)
			if err != nil {
				writeUnauthorized(w, "невалидный или просроченный токен")
				return
			}

			ctx := context.WithValue(r.Context(), UserIDContextKey, claims.UserID)
			ctx = context.WithValue(ctx, RoleContextKey, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID достаёт userID, положенный туда JWTAuth, из контекста запроса
func GetUserID(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(UserIDContextKey).(string)
	return v, ok
}

// GetRole достаёт роль, положенную туда JWTAuth, из контекста запроса
func GetRole(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(RoleContextKey).(string)
	return v, ok
}

func writeUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"error":"` + message + `"}`))
}