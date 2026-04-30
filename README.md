# yoGoodBot

Telegram бот для заказа еды.

## Запуск

1. Установите переменные окружения в `.env` файле (TELEGRAM_BOT_TOKEN, DB_*).

2. Запустите базу данных:
   ```bash
   make db-up
   ```

3. Запустите бота:
   ```bash
   go run cmd/bot/main.go
   ```

## Команды Makefile

- `make db-up` - запустить PostgreSQL в Docker
- `make db-down` - остановить базу данных
- `make db-logs` - посмотреть логи базы данных
- `make build` - собрать бинарный файл
- `make run` - собрать и запустить бинарный файл
