package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"aiserver/internal/models"
	appMiddleware "aiserver/internal/middleware"
	"aiserver/internal/repository"
	"aiserver/internal/utils"
)

type ProfileHandler struct {
	userRepo *repository.UserRepository
}

func NewProfileHandler(userRepo *repository.UserRepository) *ProfileHandler {
	return &ProfileHandler{userRepo: userRepo}
}

// Me — GET /api/me
// Возвращает профиль ТЕКУЩЕГО пользователя - id берётся не из URL, а прямо из JWT-токена
// (его туда положил middleware JWTAuth). Именно этот эндпоинт нужен фронту при заходе
// на сайт: если в браузере сохранён токен - шлём сюда запрос с Authorization: Bearer <token>.
//   - 200 + данные пользователя  → токен валиден, можно сразу показывать профиль/сайт как залогиненного
//   - 401                        → токена нет или он истёк, показываем экран логина
func (h *ProfileHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := appMiddleware.GetUserID(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "не удалось определить пользователя по токену")
		return
	}

	user, err := h.userRepo.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSONError(w, http.StatusNotFound, "пользователь не найден")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "ошибка сервера")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// GetProfile — GET /api/profile/{id}
func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "не указан id пользователя")
		return
	}

	user, err := h.userRepo.GetUserByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSONError(w, http.StatusNotFound, "пользователь не найден")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "ошибка сервера")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// UpdateProfile — PUT /api/profile/{id}
// Тип тела: multipart/form-data (НЕ JSON), т.к. заодно можно прислать файл аватарки.
// Текстовые поля формы: full_name, username - оба опциональны, можно прислать только одно.
// Файл: поле "avatar" - тоже опционально. Если прислан - аватарка обновится тем же запросом.
// Должно быть передано хотя бы что-то одно (иначе 400).
func (h *ProfileHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "не указан id пользователя")
		return
	}

	// ограничиваем размер тела запроса ещё до парсинга формы (актуально, если приложен файл)
	r.Body = http.MaxBytesReader(w, r.Body, maxAvatarUploadSize)
	if err := r.ParseMultipartForm(maxAvatarUploadSize); err != nil {
		writeJSONError(w, http.StatusBadRequest, "форма некорректна или файл слишком большой (макс. 8МБ)")
		return
	}

	var req models.UpdateProfileRequest
	if v := r.FormValue("full_name"); v != "" {
		req.FullName = &v
	}
	if v := r.FormValue("username"); v != "" {
		req.Username = &v
	}

	// файл аватарки в этом запросе опционален - если его нет, r.FormFile вернёт ошибку,
	// и мы просто не будем трогать аватарку
	file, header, fileErr := r.FormFile("avatar")
	hasAvatar := fileErr == nil
	if hasAvatar {
		defer file.Close()
		if !isAllowedImageType(header.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusBadRequest, "поддерживаются только jpeg, png, gif")
			return
		}
	}

	if req.FullName == nil && req.Username == nil && !hasAvatar {
		writeJSONError(w, http.StatusBadRequest, "нечего обновлять: передай full_name, username и/или файл avatar")
		return
	}

	var user *models.User
	var err error

	// сначала обновляем текстовые поля, если они переданы
	if req.FullName != nil || req.Username != nil {
		user, err = h.userRepo.UpdateProfile(r.Context(), id, req)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				writeJSONError(w, http.StatusNotFound, "пользователь не найден")
				return
			}
			if errors.Is(err, repository.ErrUserAlreadyExists) {
				writeJSONError(w, http.StatusConflict, "такой username уже занят")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "ошибка сервера")
			return
		}
	}

	// затем, если пришёл файл - обрабатываем и сохраняем новую аватарку
	if hasAvatar {
		fullURL, thumbURL, saveErr := utils.SaveAvatar(file, id)
		if saveErr != nil {
			writeJSONError(w, http.StatusBadRequest, "не удалось обработать изображение: "+saveErr.Error())
			return
		}

		user, err = h.userRepo.UpdateAvatar(r.Context(), id, fullURL, thumbURL)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				writeJSONError(w, http.StatusNotFound, "пользователь не найден")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "не удалось сохранить аватарку")
			return
		}
	}

	writeJSON(w, http.StatusOK, user)
}

// ---- общие хелперы для всех хендлеров пакета ----

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, models.ErrorResponse{Error: message})
}