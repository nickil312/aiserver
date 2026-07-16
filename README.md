# aiserver

Go-сервер: PostgreSQL + JWT-регистрация/авторизация + профиль пользователя + аватарки.

## Структура

```
aiserver/
├── main.go
├── go.mod
├── .env.example
├── sql/
│   ├── schema.sql              # полная схема (для новой БД)
│   └── migration_avatar.sql    # миграция, если БД уже была создана раньше
├── uploads/
│   └── avatars/
│       └── default/            # сюда положи 2 файла: full.jpg и thumb.jpg (дефолтная аватарка)
└── internal/
    ├── constants/avatar.go     # пути к дефолтной аватарке
    ├── config/config.go
    ├── database/database.go
    ├── models/user.go
    ├── repository/user_repository.go
    ├── handlers/
    │   ├── auth.go
    │   ├── profile.go          # GetProfile + UpdateProfile
    │   └── avatar.go           # UploadAvatar + GetAvatar
    ├── middleware/auth.go
    └── utils/
        ├── jwt.go
        ├── password.go
        └── image.go            # обработка и сохранение аватарки
```

## Важно перед первым запуском

1. **Положи дефолтную аватарку** в `uploads/avatars/default/`:
   - `full.jpg`
   - `thumb.jpg`

   Это те самые файлы, которые видит пользователь, пока не загрузил свою. Если хочешь
   другие названия/путь — поменяй константы в `internal/constants/avatar.go` **и**
   `DEFAULT` в `sql/schema.sql` / `sql/migration_avatar.sql` (там те же строки).

2. **БД**:
   - Если база новая — выполни `sql/schema.sql`.
   - Если база уже была создана раньше (по старой схеме без аватарок) — выполни
     `sql/migration_avatar.sql`, это просто добавит недостающие колонки.

3. **Зависимости**:
   ```bash
   go mod tidy
   ```
   (добавилась новая библиотека `golang.org/x/image` — она нужна для ресайза/обрезки картинок)

## Запуск

```bash
go run main.go
```

## Эндпоинты

Все примеры ниже — в дополнение к уже существующим `/api/register` и `/api/login`
(без изменений, см. предыдущий README).

### Обновление профиля — `PUT /api/profile/{id}`

Требует `Authorization: Bearer <token>`.

Body (оба поля опциональны — частичное обновление):
```json
{
  "full_name": "Новое Имя",
  "username": "new_username"
}
```

Ответ `200 OK` — обновлённый объект пользователя.

### Загрузка аватарки — `POST /api/profile/{id}/avatar`

Требует `Authorization: Bearer <token>`.

Тип тела: **multipart/form-data**, поле файла называется `avatar`.

В Postman: Body → form-data → Key: `avatar`, тип **File** → выбрать картинку (jpeg/png/gif, до 8 МБ).

При загрузке сервер:
1. Декодирует картинку.
2. Сохраняет **полную версию** (с ограничением макс. стороны 1024px, чтобы не хранить
   огромные исходники) → `uploads/avatars/{id}/full.jpg`.
3. Обрезает по центру до квадрата и сохраняет **сжатую превьюшку** 300x300px, качество
   пожёстче → `uploads/avatars/{id}/thumb.jpg`.
4. Обновляет пути в БД.

Ответ `200 OK` — объект пользователя с новыми `avatar_full` / `avatar_thumb`.

### Просмотр аватарки — `GET /api/avatar/{id}?size=thumb|full`

Требует `Authorization: Bearer <token>`. По умолчанию (`size` не указан) отдаёт превью.

Отдаёт сами байты картинки напрямую (можно вставлять в `<img src="...">`).

### Прямая ссылка на файл (без API-обёртки)

Так как `/uploads/*` раздаётся статикой, можно обращаться к файлу и напрямую по пути,
который приходит в полях `avatar_full` / `avatar_thumb` объекта пользователя, например:
```
http://localhost:8080/uploads/avatars/b1a2.../thumb.jpg
```
Это **не защищено JWT** (иначе `<img src>` на фронте не смог бы её просто так подгрузить).
Если нужно закрыть и это — вынеси `r.Handle("/uploads/*", ...)` внутрь защищённой группы
роутов в `main.go`.

## Настройки размеров/качества

Меняются в `internal/utils/image.go`:
```go
FullMaxSide  = 1024 // макс. сторона полной версии
ThumbSide    = 300  // сторона квадратного превью
FullQuality  = 90   // качество JPEG полной версии
ThumbQuality = 75   // качество JPEG превью
```