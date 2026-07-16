package utils

import (
	"fmt"
	"image"
	_ "image/gif" // регистрируем декодеры форматов, чтобы image.Decode их распознавал
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

const (
	// AvatarsDir - папка на диске (относительно рабочей директории процесса),
	// где хранятся все загруженные аватарки, по одной подпапке на пользователя
	AvatarsDir = "uploads/avatars"

	FullMaxSide  = 1024 // макс. сторона "полной" версии в пикселях - защита от гигантских файлов
	ThumbSide    = 300  // сторона квадратной превьюшки в пикселях
	FullQuality  = 90   // качество JPEG для полной версии
	ThumbQuality = 75   // качество JPEG для превью - сильнее сжато, чтобы мало весило
)

// SaveAvatar принимает файл, загруженный пользователем (r.FormFile), декодирует его,
// сохраняет на диск в двух вариантах и возвращает URL-пути, которые дальше кладутся в БД.
func SaveAvatar(file io.Reader, userID string) (fullURL string, thumbURL string, err error) {
	img, _, err := image.Decode(file)
	if err != nil {
		return "", "", fmt.Errorf("не удалось распознать изображение (поддерживаются jpeg, png, gif): %w", err)
	}

	userDir := filepath.Join(AvatarsDir, userID)
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		return "", "", fmt.Errorf("не удалось создать папку для аватарки: %w", err)
	}

	// 1. Полная версия - без обрезки, но с ограничением максимальной стороны
	fullImg := resizeIfLarger(img, FullMaxSide)
	fullPath := filepath.Join(userDir, "full.jpg")
	if err := saveJPEG(fullImg, fullPath, FullQuality); err != nil {
		return "", "", err
	}

	// 2. Превью - обрезаем по центру до квадрата и сильно ужимаем (для списков, шапки профиля и т.п.)
	thumbImg := cropToSquareAndResize(img, ThumbSide)
	thumbPath := filepath.Join(userDir, "thumb.jpg")
	if err := saveJPEG(thumbImg, thumbPath, ThumbQuality); err != nil {
		return "", "", err
	}

	fullURL = "/" + filepath.ToSlash(fullPath)
	thumbURL = "/" + filepath.ToSlash(thumbPath)
	return fullURL, thumbURL, nil
}

// resizeIfLarger уменьшает изображение, если большая сторона превышает maxSide,
// сохраняя пропорции. Если изображение и так меньше - возвращает без изменений.
func resizeIfLarger(img image.Image, maxSide int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	if w <= maxSide && h <= maxSide {
		return img
	}

	var newW, newH int
	if w > h {
		newW = maxSide
		newH = h * maxSide / w
	} else {
		newH = maxSide
		newW = w * maxSide / h
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	return dst
}

// cropToSquareAndResize обрезает изображение по центру до квадрата (по меньшей стороне),
// затем масштабирует до size x size - классическая "аватарка".
func cropToSquareAndResize(img image.Image, size int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	side := w
	if h < side {
		side = h
	}

	offsetX := (w - side) / 2
	offsetY := (h - side) / 2
	cropRect := image.Rect(b.Min.X+offsetX, b.Min.Y+offsetY, b.Min.X+offsetX+side, b.Min.Y+offsetY+side)

	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, cropRect, draw.Over, nil)
	return dst
}

func saveJPEG(img image.Image, path string, quality int) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("не удалось создать файл %s: %w", path, err)
	}
	defer f.Close()

	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: quality}); err != nil {
		return fmt.Errorf("не удалось сохранить jpeg %s: %w", path, err)
	}
	return nil
}