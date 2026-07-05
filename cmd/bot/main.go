package main

import (
	"log"
	"os"

	"02_yo_good/02_tgbot_interfaces/database/migrations"
	"02_yo_good/02_tgbot_interfaces/internal/app"
	"02_yo_good/02_tgbot_interfaces/internal/config"
	"02_yo_good/02_tgbot_interfaces/internal/database"
	"02_yo_good/02_tgbot_interfaces/internal/handlers"
	"02_yo_good/02_tgbot_interfaces/internal/infrastructure"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/order"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/product"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 0. Инициализация логгера и конфигурации
	logger := log.New(os.Stdout, "BOT : ", log.LstdFlags|log.Lshortfile)

	cfg, err := config.New()
	if err != nil {
		logger.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// 1. Миграции БД
	if err := database.RunMigrations(cfg.DatabaseDSN, migrations.FS); err != nil {
		logger.Fatalf("Ошибка применения миграций: %v", err)
	}
	logger.Println("Миграции применены")

	// 2. Инициализация слоя инфраструктуры
	// Telegram
	botAPI, err := tgbotapi.NewBotAPI(cfg.TelegramBotToken)
	if err != nil {
		logger.Fatalf("Ошибка инициализации Telegram API: %v", err)
	}
	botAPI.Debug = false
	logger.Printf("Авторизован как %s", botAPI.Self.UserName)

	sender := infrastructure.NewSender(botAPI)
	receiver := infrastructure.NewReceiver(botAPI)

	// База данных
	db, err := gorm.Open(postgres.Open(cfg.DatabaseDSN), &gorm.Config{})
	if err != nil {
		logger.Fatalf("Ошибка подключения к БД: %v", err)
	}

	// 3. Инициализация репозиториев
	orderRepo := order.NewPostgresOrderRepository(db)
	productRepo := product.NewPostgresProductRepository(db)

	// 4. Инициализация обработчиков (бизнес-логика)
	orderHandler := handlers.NewOrderHandler(orderRepo, productRepo)

	// 5. Сборка ядра приложения
	botApp := app.NewApplication(orderHandler, sender, receiver, logger)

	// 6. Запуск бота
	logger.Println("Бот запущен...")
	if err := botApp.Run(); err != nil {
		logger.Fatalf("Ошибка при работе бота: %v", err)
	}
}
