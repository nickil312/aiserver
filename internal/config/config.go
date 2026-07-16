package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config хранит все настройки приложения, собранные из переменных окружения
type Config struct {
	ServerPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret     string
	JWTTTLMinutes int
}

// Load читает .env (если файл есть) и переменные окружения, возвращает Config
func Load() (*Config, error) {
	_ = godotenv.Load()

	ttlStr := getEnv("JWT_TTL_MINUTES", "60")
	ttl, err := strconv.Atoi(ttlStr)
	if err != nil {
		return nil, fmt.Errorf("некорректное значение JWT_TTL_MINUTES: %w", err)
	}

	cfg := &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5433"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "aiserver_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret:     getEnv("JWT_SECRET", "asdfsfsdfdsfsdfsdfjweiouiuoweiouioiouiulfkdslfksdl"),
		JWTTTLMinutes: ttl,
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET не задан")
	}

	return cfg, nil
}

// DSN собирает строку подключения к PostgreSQL для pgx
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}