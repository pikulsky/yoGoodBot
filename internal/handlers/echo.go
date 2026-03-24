package handlers

import "02_yo_good/02_tgbot_interfaces/internal/app"

// EchoHandler реализует интерфейс app.Handler
type EchoHandler struct{}

func NewEchoHandler() *EchoHandler {
	return &EchoHandler{}
}

// HandleMessage обрабатывает сообщение и отправляет ответ обратно пользователю
func (h *EchoHandler) HandleMessage(msg app.Message, sender app.Sender) error {
	response := app.Message{
		ChatID: msg.ChatID,
		Text:   "Эхо-ответ: " + msg.Text,
	}
	// Отправляем сообщение, используя абстрактный интерфейс Sender
	return sender.SendMessage(response)
}

// // Допустим, у нас появился интерфейс для базы данных
// type UserRepository interface {
// 	SaveUser(chatID int64) error
// }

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
