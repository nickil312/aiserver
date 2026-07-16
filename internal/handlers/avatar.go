package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"aiserver/internal/repository"
	"aiserver/internal/utils"
)

// maxAvatarUploadSize - ограничение на размер загружаемого файла (защита от нагрузки на систему)
const maxAvatarUploadSize = 8 << 20 // 8 МБ

type AvatarHandler struct {
	userRepo *repository.UserRepository
}

func NewAvatarHandler(userRepo *repository.UserRepository) *AvatarHandler {
	return &AvatarHandler{userRepo: userRepo}
}

// UploadAvatar — POST /api/profile/{id}/avatar
// Ожидает multipart/form-data с полем "avatar" (файл картинки).
// Сохраняет 2 версии на диск (полную и сжатую квадратную превьюшку) и обновляет пути в БД.
func (h *AvatarHandler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "не указан id пользователя")
		return
	}

	// ограничиваем размер тела запроса ещё до парсинга формы
	r.Body = http.MaxBytesReader(w, r.Body, maxAvatarUploadSize)
	if err := r.ParseMultipartForm(maxAvatarUploadSize); err != nil {
		writeJSONError(w, http.StatusBadRequest, "файл слишком большой или форма некорректна (макс. 8МБ)")
		return
	}

	file, header, err := r.FormFile("avatar")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "не найден файл в поле формы 'avatar'")
		return
	}
	defer file.Close()

	if !isAllowedImageType(header.Header.Get("Content-Type")) {
		writeJSONError(w, http.StatusBadRequest, "поддерживаются только jpeg, png, gif")
		return
	}

	fullURL, thumbURL, err := utils.SaveAvatar(file, id)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "не удалось обработать изображение: "+err.Error())
		return
	}

	user, err := h.userRepo.UpdateAvatar(r.Context(), id, fullURL, thumbURL)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSONError(w, http.StatusNotFound, "пользователь не найден")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "не удалось сохранить аватарку")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// GetAvatar — GET /api/avatar/{id}?size=thumb|full (по умолчанию thumb)
// Отдаёт сам файл картинки напрямую (Content-Type проставится автоматически по расширению).
func (h *AvatarHandler) GetAvatar(w http.ResponseWriter, r *http.Request) {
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

	path := user.AvatarThumbURL
	if r.URL.Query().Get("size") == "full" {
		path = user.AvatarFullURL
	}

	// path вида "/uploads/avatars/{id}/thumb.jpg" - убираем ведущий слэш, т.к. файлы лежат
	// относительно рабочей директории процесса
	http.ServeFile(w, r, strings.TrimPrefix(path, "/"))
}

func isAllowedImageType(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/gif":
		return true
	default:
		return false
	}
}