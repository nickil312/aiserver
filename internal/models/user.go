package models

import "time"

// User - модель пользователя в БД
type User struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	Username       string    `json:"username"`
	PasswordHash   string    `json:"-"` // никогда не отдаём хэш пароля наружу
	FullName       string    `json:"full_name"`
	AvatarFullURL  string    `json:"avatar_full"`  // путь к полной версии аватарки
	AvatarThumbURL string    `json:"avatar_thumb"` // путь к сжатой квадратной превьюшке
	RoleID         string    `json:"role_id"`
	RoleName       string    `json:"role"` // "admin" / "support" / "user" - см. internal/constants/roles.go
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// RegisterRequest - тело запроса на регистрацию
type RegisterRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

// LoginRequest - тело запроса на авторизацию
// Login может быть либо email, либо username
type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// UpdateProfileRequest - тело запроса на обновление данных профиля.
// Указатели нужны, чтобы отличать "поле не передали" (nil) от "передали пустую строку" -
// это даёт частичное обновление: можно прислать только full_name, не трогая username.
type UpdateProfileRequest struct {
	FullName *string `json:"full_name"`
	Username *string `json:"username"`
}

// AuthResponse - ответ при успешной регистрации/логине
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// ErrorResponse - единый формат ошибок
type ErrorResponse struct {
	Error string `json:"error"`
}