package main

import (
	"fmt"
	"log"
	"os"

	"02_yo_good/02_tgbot_interfaces/internal/app"
	"02_yo_good/02_tgbot_interfaces/internal/handlers"
	"02_yo_good/02_tgbot_interfaces/internal/infrastructure"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/order"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("warning: .env not loaded: %v", err)
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	fmt.Println("Bot is running...")

	// 1. Инициализация слоя инфраструктуры (Telegram API)
	sender, err := infrastructure.NewSender(token)
	if err != nil {
		log.Fatalf("Ошибка инициализации Telegram sender: %v", err)
	}

	receiver, err := infrastructure.NewReceiver(token)
	if err != nil {
		log.Fatalf("Ошибка инициализации Telegram receiver: %v", err)
	}

	// 2. Инициализация слоя обработчиков (бизнес-логика)
	// Инициализация БД
	db, err := infrastructure.NewDatabase()
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}

	orderRepo := order.NewPostgresOrderRepository(db)
	orderHandler := handlers.NewOrderHandler(orderRepo)

	// 3. Сборка ядра приложения
	botApp := app.NewApplication(orderHandler, sender, receiver)

	// 4. Запуск бота (бесконечный цикл / polling)
	if err := botApp.Run(); err != nil {
		log.Fatalf("Ошибка при работе бота: %v", err)
	}
}
