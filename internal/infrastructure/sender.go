package infrastructure

import (
	"02_yo_good/02_tgbot_interfaces/internal/app"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Sender реализует интерфейс app.Sender для отправки сообщений через Telegram API.
type Sender struct {
	bot *tgbotapi.BotAPI
}

// NewSender создает новый экземпляр Sender.
func NewSender(bot *tgbotapi.BotAPI) *Sender {
	return &Sender{bot: bot}
}

func (s *Sender) SendMessage(msg app.Message) error {
	message := tgbotapi.NewMessage(msg.ChatID, msg.Text)
	_, err := s.bot.Send(message)
	if err != nil {
		return fmt.Errorf("ошибка отправки сообщения: %w", err)
	}
	return nil
}
