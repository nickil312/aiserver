-- ============================================================
-- Схема БД для aiserver
-- Выполнить в DataGrip на пустой базе (например, aiserver_db)
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS users (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email            VARCHAR(255) UNIQUE NOT NULL,
    username         VARCHAR(100) UNIQUE NOT NULL,
    password_hash    VARCHAR(255) NOT NULL,
    full_name        VARCHAR(255),
    avatar_full_url  VARCHAR(500) NOT NULL DEFAULT '/uploads/avatars/default/full.jpg',
    avatar_thumb_url VARCHAR(500) NOT NULL DEFAULT '/uploads/avatars/default/thumb.jpg',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users (username);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();




    -- ============================================================
-- Миграция: добавить поля аватарки в уже существующую таблицу users
-- Выполни это в DataGrip, если БД у тебя уже была создана раньше
-- (по старой schema.sql без avatar-полей)
-- ============================================================

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS avatar_full_url  VARCHAR(500) NOT NULL DEFAULT '/uploads/avatars/default/full.jpg',
    ADD COLUMN IF NOT EXISTS avatar_thumb_url VARCHAR(500) NOT NULL DEFAULT '/uploads/avatars/default/thumb.jpg';