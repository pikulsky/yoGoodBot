package handlers

import (
	"fmt"
	"strconv"
	"strings"

	"02_yo_good/02_tgbot_interfaces/internal/app"
	"02_yo_good/02_tgbot_interfaces/internal/models"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/order"
)

// OrderHandler реализует интерфейс app.Handler для обработки заказов
type OrderHandler struct {
	orderRepo order.OrderRepository
}

func NewOrderHandler(repo order.OrderRepository) *OrderHandler {
	return &OrderHandler{orderRepo: repo}
}

// HandleMessage парсит сообщение как заказ и сохраняет его в БД
func (h *OrderHandler) HandleMessage(msg app.Message, sender app.Sender) error {
	// Парсим сообщение
	orderText := strings.TrimSpace(msg.Text)
	if orderText == "" {
		response := app.Message{
			ChatID: msg.ChatID,
			Text:   "Пожалуйста, введите текст заказа.",
		}
		return sender.SendMessage(response)
	}

	phone := strconv.FormatInt(msg.ChatID, 10)

	// Telegram contact должен быть в формате @username
	telegramContact := formatTelegramContact(msg.Username)

	// Создаем заказ
	newOrder := &models.Order{
		CustomerName:    fmt.Sprintf("Telegram_%d", msg.ChatID),
		TelegramContact: telegramContact,
		Phone:           stringPtr(phone),
		Comments:        stringPtr(orderText),
		IsClosed:        false,
		IsPaid:          false,
		Status:          "pending",
	}

	// Сохраняем в репозиторий
	err := h.orderRepo.Create(newOrder)
	if err != nil {
		response := app.Message{
			ChatID: msg.ChatID,
			Text:   fmt.Sprintf("Ошибка при сохранении заказа: %v", err),
		}
		return sender.SendMessage(response)
	}

	// Отправляем подтверждение
	response := app.Message{
		ChatID: msg.ChatID,
		Text:   fmt.Sprintf("Заказ принят! ID: %d\nТекст: %s\nСтатус: %s", newOrder.OrderID, orderText, newOrder.Status),
	}
	return sender.SendMessage(response)
}

func stringPtr(value string) *string {
	return &value
}

func formatTelegramContact(username string) *string {
	if username == "" {
		return nil
	}
	if strings.HasPrefix(username, "@") {
		return stringPtr(username)
	}
	return stringPtr("@" + username)
}

// // Теперь обработчик хранит внутри себя зависимости
// type EchoHandler struct {
// 	logger *log.Logger
// 	repo   UserRepository
// }

// // В конструктор мы передаем эти зависимости
// func NewEchoHandler(logger *log.Logger, repo UserRepository) *EchoHandler {
// 	return &EchoHandler{
// 		logger: logger,
// 		repo:   repo,
// 	}
// }

// func (h *EchoHandler) HandleMessage(msg app.Message, sender app.Sender) error {
// 	// Теперь мы можем использовать базу данных и логгер прямо в обработчике
// 	h.logger.Printf("Получено сообщение: %s", msg.Text)
// 	h.repo.SaveUser(msg.ChatID)

// 	response := app.Message{
// 		ChatID: msg.ChatID,
// 		Text:   "Эхо-ответ: " + msg.Text,
// 	}
// 	return sender.SendMessage(response)
// }
