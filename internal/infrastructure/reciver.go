package infrastructure

import (
	"02_yo_good/02_tgbot_interfaces/internal/app"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Receiver реализует интерфейс app.Receiver для получения обновлений из Telegram API.
type Receiver struct {
	bot *tgbotapi.BotAPI
}

// NewReceiver создает новый экземпляр Receiver.
// Он должен использовать тот же экземпляр *tgbotapi.BotAPI, что и Sender.
func NewReceiver(bot *tgbotapi.BotAPI) *Receiver {
	return &Receiver{bot: bot}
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

			user := update.Message.From
			if update.Message.ForwardFrom != nil {
				user = update.Message.ForwardFrom
			}

			updates <- app.Message{
				ChatID:    update.Message.Chat.ID,
				UserID:    user.ID,
				Text:      update.Message.Text,
				Username:  user.UserName,
				FirstName: user.FirstName,
				LastName:  user.LastName,
			}
		}
	}()

	return updates, nil
}
