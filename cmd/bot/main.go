package main

import (
	"fmt"
	"log"
	"os"

	"02_yo_good/02_tgbot_interfaces/internal/app"
	"02_yo_good/02_tgbot_interfaces/internal/handlers"
	"02_yo_good/02_tgbot_interfaces/internal/infrastructure"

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
	echoHandler := handlers.NewEchoHandler()

	// 3. Сборка ядра приложения
	botApp := app.NewApplication(echoHandler, sender, receiver)

	// 4. Запуск бота (бесконечный цикл / polling)
	if err := botApp.Run(); err != nil {
		log.Fatalf("Ошибка при работе бота: %v", err)
	}
}
