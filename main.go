package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	appConfig "aiserver/internal/config"
	"aiserver/internal/constants"
	"aiserver/internal/database"
	"aiserver/internal/handlers"
	appMiddleware "aiserver/internal/middleware"
	"aiserver/internal/repository"
)

func main() {
	cfg, err := appConfig.Load()
	if err != nil {
		log.Fatalf("ошибка загрузки конфига: %v", err)
	}

	pool, err := database.New(cfg)
	if err != nil {
		log.Fatalf("ошибка подключения к БД: %v", err)
	}
	defer pool.Close()
	log.Println("подключение к PostgreSQL установлено")

	userRepo := repository.NewUserRepository(pool)

	authHandler := handlers.NewAuthHandler(userRepo, cfg.JWTSecret, cfg.JWTTTLMinutes)
	profileHandler := handlers.NewProfileHandler(userRepo)
	avatarHandler := handlers.NewAvatarHandler(userRepo)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Настройка CORS middleware
r.Use(cors.Handler(cors.Options{
    // Разрешаем запросы с вашего фронтенда
    AllowedOrigins:   []string{"http://localhost:3000"}, 
    // Методы, которые может использовать фронтенд
    AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    // Разрешенные заголовки в запросах
    AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
    // Заголовки, которые фронтенд может читать из ответа сервера
    ExposedHeaders:   []string{"Link"},
    // Разрешаем отправку кук и заголовка Authorization (если применимо)
    AllowCredentials: true,
    // Максимальное время кэширования preflight-запроса браузером (в секундах)
    MaxAge:           300, 
}))
	// раздаём загруженные файлы (аватарки) как статику: /uploads/avatars/{id}/thumb.jpg и т.п.
	workDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("не удалось определить рабочую директорию: %v", err)
	}
	uploadsDir := http.Dir(filepath.Join(workDir, "uploads"))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(uploadsDir)))

	r.Route("/api", func(r chi.Router) {
		// публичные роуты
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)

		// защищённые роуты - требуют валидный JWT (доступны любой роли)
		r.Group(func(r chi.Router) {
			r.Use(appMiddleware.JWTAuth(cfg.JWTSecret))

			// "кто я" - для фронта: проверить сохранённый токен и сразу получить данные профиля
			r.Get("/me", profileHandler.Me)

			r.Get("/profile/{id}", profileHandler.GetProfile)
			r.Put("/profile/{id}", profileHandler.UpdateProfile)

			r.Post("/profile/{id}/avatar", avatarHandler.UploadAvatar)
			r.Get("/avatar/{id}", avatarHandler.GetAvatar)
		})

		// ПРИМЕР: роуты, доступные ТОЛЬКО admin
		r.Group(func(r chi.Router) {
			r.Use(appMiddleware.JWTAuth(cfg.JWTSecret))
			r.Use(appMiddleware.RequireRole(constants.RoleAdmin))

			r.Get("/admin/ping", demoRoleHandler("привет, admin! это видно только тебе"))
		})

		// ПРИМЕР: роуты, доступные admin ИЛИ support (например, будущий чат/тикеты поддержки)
		r.Group(func(r chi.Router) {
			r.Use(appMiddleware.JWTAuth(cfg.JWTSecret))
			r.Use(appMiddleware.RequireRole(constants.RoleAdmin, constants.RoleSupport))

			r.Get("/support/ping", demoRoleHandler("привет! это видно admin и support"))
		})
	})

	addr := ":" + cfg.ServerPort
	log.Printf("сервер запущен на %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
}

// demoRoleHandler - демонстрационный хендлер, показывающий, что userID и role
// уже доступны из контекста запроса (их туда положил JWTAuth). Удали, когда
// сделаешь реальный функционал вместо /admin/ping и /support/ping.
func demoRoleHandler(message string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := appMiddleware.GetUserID(r.Context())
		role, _ := appMiddleware.GetRole(r.Context())

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": message,
			"user_id": userID,
			"role":    role,
		})
	}
}