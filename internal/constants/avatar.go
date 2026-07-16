package constants

// Пути к аватарке по умолчанию, которая ставится пользователю при регистрации.
// Файлы full.jpg и thumb.jpg нужно самому положить в uploads/avatars/default/.
// Если захочешь их переименовать/перенести - поменяй значения только тут,
// и не забудь обновить DEFAULT в sql/schema.sql (там тоже прописаны эти пути).
const (
	DefaultAvatarFullURL  = "/uploads/avatars/default/full.jpg"
	DefaultAvatarThumbURL = "/uploads/avatars/default/thumb.jpg"
)