package infrastructure

import (
	"02_yo_good/02_tgbot_interfaces/internal/app"
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ConsoleReceiver реализует интерфейс app.Receiver для тестирования
type ConsoleReceiver struct{}

func NewConsoleReceiver() *ConsoleReceiver {
	return &ConsoleReceiver{}
}

// Receive считывает ввод с клавиатуры и отправляет его в канал обновлений
func (r *ConsoleReceiver) Receive() (<-chan app.Message, error) {
	updates := make(chan app.Message)

	go func() {
		defer close(updates)
		reader := bufio.NewReader(os.Stdin)
		fmt.Println("Введите сообщение (или 'exit' для выхода):")
		for {
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			if text == "exit" {
				break
			}
			if text != "" {
				updates <- app.Message{ChatID: 1, Text: text}
			}
		}
	}()

	return updates, nil
}
