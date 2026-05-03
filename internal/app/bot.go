package app

import "log"

// Message представляет базовую структуру сообщения
type Message struct {
	ChatID    int64
	UserID    int64
	Text      string
	Username  string
	FirstName string
	LastName  string
}

// Sender — интерфейс для отправки сообщений.
// Абстрагирует конкретный Telegram API (позволяет легко менять библиотеки или использовать моки).
type Sender interface {
	SendMessage(msg Message) error
}

// Receiver — интерфейс для получения входящих сообщений (polling/webhook).
type Receiver interface {
	Receive() (<-chan Message, error)
}

// Handler — интерфейс для бизнес-логики обработки входящих сообщений.
type Handler interface {
	HandleMessage(msg Message, sender Sender) error
}

// Application связывает получение обновлений и логику их обработки
type Application struct {
	handler  Handler
	sender   Sender
	receiver Receiver
	logger   *log.Logger
}

func NewApplication(h Handler, s Sender, r Receiver, l *log.Logger) *Application {
	return &Application{handler: h, sender: s, receiver: r, logger: l}
}

func (a *Application) ProcessUpdate(msg Message) error {
	return a.handler.HandleMessage(msg, a.sender)
}

// Run запускает бесконечный цикл обработки входящих сообщений
func (a *Application) Run() error {
	updates, err := a.receiver.Receive()
	if err != nil {
		return err
	}
	// Цикл будет работать, пока канал updates не закроется
	for msg := range updates {
		if err := a.ProcessUpdate(msg); err != nil {
			a.logger.Printf("Ошибка обработки сообщения: %v", err)
		}
	}
	return nil
}
