package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config хранит всю конфигурацию приложения.
type Config struct {
	TelegramBotToken string
	DatabaseDSN      string
}

// New загружает конфигурацию из переменных окружения.
func New() (*Config, error) {
	// Пытаемся загрузить переменные из .env файла
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: .env not loaded: %v", err)
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("переменная окружения TELEGRAM_BOT_TOKEN не установлена")
	}

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		// Для локального запуска можно подставить значение по умолчанию
		dsn = "host=localhost port=5432 user=postgres password=your_password dbname=yogood_tst sslmode=disable"
	}

	return &Config{
		TelegramBotToken: token,
		DatabaseDSN:      dsn,
	}, nil
}
