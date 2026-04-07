package infrastructure

import (
	"fmt"

	"02_yo_good/02_tgbot_interfaces/internal/app"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Sender реализует интерфейс app.Sender для отправки сообщений через Telegram API.
type Sender struct {
	bot *tgbotapi.BotAPI
}

func NewSender(botToken string) (*Sender, error) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		return nil, fmt.Errorf("создание Telegram API клиента: %w", err)
	}

	return &Sender{bot: bot}, nil
}

func (s *Sender) SendMessage(msg app.Message) error {
	message := tgbotapi.NewMessage(msg.ChatID, msg.Text)
	_, err := s.bot.Send(message)
	if err != nil {
		return fmt.Errorf("ошибка отправки сообщения Telegram: %w", err)
	}
	return nil
}
