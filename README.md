# yoGoodBot

Telegram бот для заказа еды.

## Запуск

1. Создайте `.env` из шаблона `.env.example` и заполните своими значениями:
   ```bash
   cp .env.example .env
   ```

2. Запустите базу данных PostgreSQL:
   ```bash
   make db-up
   ```

3. Запустите бота — миграции применятся автоматически при старте:
   ```bash
   make dev   # с hot-reload
   # или
   make run   # build + run
   ```

## Миграции

Миграции управляются через [golang-migrate](https://github.com/golang-migrate/migrate). Файлы лежат в `database/migrations/` в формате `<timestamp>_name.up.sql` / `<timestamp>_name.down.sql`, где `<timestamp>` — время создания миграции (`YYYYMMDDHHMMSS`). Временная метка вместо порядкового номера исключает конфликт версий, когда две миграции создаются в параллельных ветках.

При каждом старте бота все pending-миграции применяются автоматически. Текущая версия хранится в таблице `public.schema_migrations`.

### Команды

| Команда | Что делает |
|---|---|
| `make migrate-up` | Применить все pending-миграции |
| `make migrate-down` | Откатить последнюю миграцию |
| `make migrate-version` | Показать текущую версию |
| `make migrate-create name=foo` | Создать новую пару `.up.sql` / `.down.sql` |
| `make migrate-force v=20260425114449` | Принудительно выставить версию (без выполнения SQL) |

### Создать новую миграцию

```bash
make migrate-create name=add_delivery_address
# создаст (timestamp — текущее время):
#   database/migrations/20260710150405_add_delivery_address.up.sql
#   database/migrations/20260710150405_add_delivery_address.down.sql
```

Заполните оба файла и запустите `make migrate-up` — или просто перезапустите бота.

> **Важно:** SQL-файлы миграций должны лежать **только в корне** `database/migrations/` — без субдиректорий. Файлы запекаются в бинарник через `//go:embed *.sql`, которая не захватывает вложенные папки.

### Если БД уже существует (данные есть, migrate ещё не использовался)

Прежний запуск через `docker-entrypoint-initdb.d` не оставлял записей о версии, поэтому golang-migrate не знает, что начальная миграция уже применена, и при старте упадёт с ошибкой.

Решение — принудительно выставить текущую версию (timestamp начальной миграции) без повторного выполнения SQL:

```bash
make migrate-force v=20260425114449
```

После этого бот запустится штатно, а следующие миграции будут применяться нормально.

Если данных не жалко — проще пересоздать БД с нуля:

```bash
make db-reset   # docker compose down --volumes + up
```

## Тесты

   ```bash
   go test ./internal/handlers/ -v
   ```

имя теста содержит 1287:

   ```bash
  go test ./internal/handlers/ -run 1287 -v
   ```


## Команды Makefile

### База данных

| Команда | Что делает |
|---|---|
| `make db-up` | Запустить PostgreSQL в Docker |
| `make db-down` | Остановить контейнер |
| `make db-reset` | Пересоздать БД с нуля (удаляет все данные) |
| `make db-logs` | Логи PostgreSQL |
| `make db-psql` | Подключиться к psql в контейнере |
| `make db-query q="SELECT ..."` | Выполнить произвольный SQL |
| `make db-report` | Сводка: кто и что заказал |

### Сборка и запуск

| Команда | Что делает |
|---|---|
| `make build` | Собрать бинарный файл |
| `make run` | Собрать и запустить |
| `make dev` | Запустить с hot-reload (air) |
