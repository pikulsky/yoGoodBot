package infrastructure

import (
	"fmt"

	"02_yo_good/02_tgbot_interfaces/internal/app"
)

// ConsoleSender реализует интерфейс app.Sender для тестирования
type ConsoleSender struct{}

func NewConsoleSender() *ConsoleSender {
	return &ConsoleSender{}
}

// SendMessage выводит сообщение в консоль, вместо реальной отправки в Telegram
func (s *ConsoleSender) SendMessage(msg app.Message) error {
	fmt.Printf("[Telegram Mock] Отправка в чат %d: %s\n", msg.ChatID, msg.Text)
	return nil
}
