package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"aiserver/internal/models"
	"aiserver/internal/repository"
	"aiserver/internal/utils"
)

type AuthHandler struct {
	userRepo      *repository.UserRepository
	jwtSecret     string
	jwtTTLMinutes int
}

func NewAuthHandler(userRepo *repository.UserRepository, jwtSecret string, jwtTTLMinutes int) *AuthHandler {
	return &AuthHandler{
		userRepo:      userRepo,
		jwtSecret:     jwtSecret,
		jwtTTLMinutes: jwtTTLMinutes,
	}
}

// Register — POST /api/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "некорректное тело запроса")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Username = strings.TrimSpace(req.Username)

	if req.Email == "" || req.Username == "" || req.Password == "" {
		writeJSONError(w, http.StatusBadRequest, "email, username и password обязательны")
		return
	}
	if len(req.Password) < 6 {
		writeJSONError(w, http.StatusBadRequest, "пароль должен быть не короче 6 символов")
		return
	}

	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "не удалось обработать пароль")
		return
	}

	// аватарки при создании проставятся автоматически значениями DEFAULT из schema.sql
	user, err := h.userRepo.CreateUser(r.Context(), req.Email, req.Username, passwordHash, req.FullName)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			writeJSONError(w, http.StatusConflict, "пользователь с таким email или username уже существует")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "не удалось создать пользователя")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.RoleName, h.jwtSecret, h.jwtTTLMinutes)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "не удалось сгенерировать токен")
		return
	}

	writeJSON(w, http.StatusCreated, models.AuthResponse{Token: token, User: *user})
}

// Login — POST /api/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "некорректное тело запроса")
		return
	}

	req.Login = strings.TrimSpace(strings.ToLower(req.Login))
	if req.Login == "" || req.Password == "" {
		writeJSONError(w, http.StatusBadRequest, "login и password обязательны")
		return
	}

	user, err := h.userRepo.GetUserByLogin(r.Context(), req.Login)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSONError(w, http.StatusUnauthorized, "неверный логин или пароль")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "ошибка сервера")
		return
	}

	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		writeJSONError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}

	token, err := utils.GenerateToken(user.ID, user.RoleName, h.jwtSecret, h.jwtTTLMinutes)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "не удалось сгенерировать токен")
		return
	}

	writeJSON(w, http.StatusOK, models.AuthResponse{Token: token, User: *user})
}