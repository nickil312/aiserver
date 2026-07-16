package middleware

import "net/http"

// RequireRole должен идти В ЦЕПОЧКЕ ПОСЛЕ JWTAuth (тому нужна роль, уже положенная в контекст).
// Пропускает запрос дальше, только если роль пользователя есть среди allowedRoles,
// иначе отвечает 403 Forbidden и обрывает цепочку.
//
// Пример использования (в main.go):
//
//	r.Group(func(r chi.Router) {
//	    r.Use(appMiddleware.JWTAuth(cfg.JWTSecret))
//	    r.Use(appMiddleware.RequireRole(constants.RoleAdmin))
//	    r.Get("/admin/users", adminHandler.ListUsers)
//	})
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := GetRole(r.Context())
			if !ok {
				writeForbidden(w, "не удалось определить роль пользователя")
				return
			}

			for _, allowed := range allowedRoles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}

			writeForbidden(w, "недостаточно прав для этого действия")
		})
	}
}

func writeForbidden(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	w.Write([]byte(`{"error":"` + message + `"}`))
}