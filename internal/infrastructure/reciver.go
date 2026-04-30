package infrastructure

import (
	"fmt"

	"02_yo_good/02_tgbot_interfaces/internal/app"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Receiver реализует интерфейс app.Receiver для получения обновлений из Telegram API.
type Receiver struct {
	bot *tgbotapi.BotAPI
}

func NewReceiver(botToken string) (*Receiver, error) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		return nil, fmt.Errorf("создание Telegram API клиента: %w", err)
	}

	return &Receiver{bot: bot}, nil
}

// Receive получает обновления из Telegram и передаёт их в канал app.Message.
func (r *Receiver) Receive() (<-chan app.Message, error) {
	updates := make(chan app.Message)

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	tgUpdates := r.bot.GetUpdatesChan(updateConfig)

	go func() {
		defer close(updates)
		for update := range tgUpdates {
			if update.Message == nil {
				continue
			}

			updates <- app.Message{
				ChatID:   update.Message.Chat.ID,
				Text:     update.Message.Text,
				Username: update.Message.From.UserName,
			}
		}
	}()

	return updates, nil
}
