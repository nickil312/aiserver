package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"aiserver/internal/models"
)

var ErrUserNotFound = errors.New("пользователь не найден")
var ErrUserAlreadyExists = errors.New("пользователь с таким email или username уже существует")

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// список колонок, который переиспользуем во всех SELECT/RETURNING, чтобы не разъезжались местами.
// role_name достаём скалярным подзапросом к roles - так это работает одинаково
// и в обычном SELECT ... FROM users, и в INSERT/UPDATE ... RETURNING (там нет JOIN).
const userColumns = `
	id, email, username, password_hash, full_name, avatar_full_url, avatar_thumb_url,
	role_id, (SELECT name FROM roles WHERE roles.id = role_id) AS role_name,
	created_at, updated_at
`

func scanUser(row pgx.Row, u *models.User) error {
	return row.Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.FullName,
		&u.AvatarFullURL, &u.AvatarThumbURL,
		&u.RoleID, &u.RoleName,
		&u.CreatedAt, &u.UpdatedAt,
	)
}

// CreateUser вставляет нового пользователя. Аватарки в БД проставятся значениями DEFAULT
// из schema.sql (дефолтная аватарка) - явно их передавать не нужно.
func (r *UserRepository) CreateUser(ctx context.Context, email, username, passwordHash, fullName string) (*models.User, error) {
	query := fmt.Sprintf(`
		INSERT INTO users (email, username, password_hash, full_name)
		VALUES ($1, $2, $3, $4)
		RETURNING %s
	`, userColumns)

	var u models.User
	err := scanUser(r.pool.QueryRow(ctx, query, email, username, passwordHash, fullName), &u)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("ошибка при создании пользователя: %w", err)
	}

	return &u, nil
}

// GetUserByLogin ищет пользователя по email ИЛИ username - используется при логине
func (r *UserRepository) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM users
		WHERE email = $1 OR username = $1
	`, userColumns)

	var u models.User
	err := scanUser(r.pool.QueryRow(ctx, query, login), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("ошибка при поиске пользователя: %w", err)
	}

	return &u, nil
}

// GetUserByID ищет пользователя по id - используется для профиля и просмотра аватарки
func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM users
		WHERE id = $1
	`, userColumns)

	var u models.User
	err := scanUser(r.pool.QueryRow(ctx, query, id), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("ошибка при поиске пользователя: %w", err)
	}

	return &u, nil
}

// UpdateProfile частично обновляет full_name и/или username.
// COALESCE($1, full_name) означает: если параметр NULL (в req передали nil) - оставить как было.
func (r *UserRepository) UpdateProfile(ctx context.Context, id string, req models.UpdateProfileRequest) (*models.User, error) {
	query := fmt.Sprintf(`
		UPDATE users
		SET full_name = COALESCE($1, full_name),
		    username   = COALESCE($2, username)
		WHERE id = $3
		RETURNING %s
	`, userColumns)

	var u models.User
	err := scanUser(r.pool.QueryRow(ctx, query, req.FullName, req.Username, id), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		if isUniqueViolation(err) {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("ошибка при обновлении профиля: %w", err)
	}

	return &u, nil
}

// UpdateAvatar сохраняет в БД новые пути к файлам аватарки (полная версия + превью)
func (r *UserRepository) UpdateAvatar(ctx context.Context, id, fullURL, thumbURL string) (*models.User, error) {
	query := fmt.Sprintf(`
		UPDATE users
		SET avatar_full_url = $1, avatar_thumb_url = $2
		WHERE id = $3
		RETURNING %s
	`, userColumns)

	var u models.User
	err := scanUser(r.pool.QueryRow(ctx, query, fullURL, thumbURL, id), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("ошибка при обновлении аватарки: %w", err)
	}

	return &u, nil
}

// UpdateRole меняет роль пользователя по названию роли ("admin"/"support"/"user").
// Пока нигде не вызывается из хендлеров - задел на будущее, когда появится
// админский функционал (например, чтобы админ мог назначить кому-то роль support).
func (r *UserRepository) UpdateRole(ctx context.Context, userID string, roleName string) (*models.User, error) {
	query := fmt.Sprintf(`
		UPDATE users
		SET role_id = (SELECT id FROM roles WHERE name = $1)
		WHERE id = $2
		RETURNING %s
	`, userColumns)

	var u models.User
	err := scanUser(r.pool.QueryRow(ctx, query, roleName, userID), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		// если roleName не существует в таблице roles, подзапрос вернёт NULL,
		// а role_id имеет NOT NULL - PostgreSQL вернёт ошибку not_null_violation
		return nil, fmt.Errorf("ошибка при обновлении роли (проверь, что имя роли существует): %w", err)
	}

	return &u, nil
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}