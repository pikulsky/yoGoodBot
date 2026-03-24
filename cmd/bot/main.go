package main

import (
	"fmt"
	"log"

	"02_yo_good/02_tgbot_interfaces/internal/app"
	"02_yo_good/02_tgbot_interfaces/internal/handlers"
	"02_yo_good/02_tgbot_interfaces/internal/infrastructure"
)

func main() {
	fmt.Println("Bot is running...")

	// 1. Инициализация слоя инфраструктуры (отправка сообщений)
	sender := infrastructure.NewConsoleSender()
	receiver := infrastructure.NewConsoleReceiver()

	// 2. Инициализация слоя обработчиков (бизнес-логика)
	echoHandler := handlers.NewEchoHandler()

	// 3. Сборка ядра приложения
	botApp := app.NewApplication(echoHandler, sender, receiver)

	// 4. Запуск бота (бесконечный цикл / polling)
	if err := botApp.Run(); err != nil {
		log.Fatalf("Ошибка при работе бота: %v", err)
	}
}
