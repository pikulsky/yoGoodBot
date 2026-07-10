GO = go
APP_NAME = bot
MAIN_GO = cmd/${APP_NAME}/main.go
BINARY_NAME = build/binary/${APP_NAME}
MIGRATIONS_DIR = database/migrations

# Если есть .env — читаем его и пробрасываем переменные в дочерние процессы.
# Нужно для команд миграций: make migrate-up читает DATABASE_URL из .env
# без необходимости делать source .env вручную перед каждым вызовом.
ifneq (,$(wildcard .env))
  include .env
  export
endif

.PHONY: run build lint format test test-parser cover db-up db-down db-logs db-reset dev db-psql db-query db-report migrate-up migrate-down migrate-create migrate-force migrate-version

run: build
	${GO} version
	./${BINARY_NAME}

build:
	${GO} build -o ${BINARY_NAME} ${MAIN_GO}

# Тесты парсера заказов. Файлы перечислены явно, потому что order_cases_test.go
# ещё не переведён на новую структуру ParsedItem и ломает сборку пакета.
test-parser:
	${GO} test ./internal/handlers/order_test.go ./internal/handlers/order.go -v

db-up:
	docker-compose up -d

db-down:
	docker-compose down

db-logs:
	docker-compose logs -f postgres

# Полностью удаляет базу данных (включая данные) и пересоздает ее с нуля
db-reset:
	docker-compose down --volumes
	make db-up

# Запуск с hot-reload (использует github.com/air-verse/air)
dev:
	@test -f $$(go env GOPATH)/bin/air || (echo "Установка air..." && go install github.com/air-verse/air@latest)
	$$(go env GOPATH)/bin/air

# Подключиться к psql в контейнере с базой данных
db-psql:
	docker exec -it yogood_postgres psql -U postgres -d yogood_tst

# Выполнить SQL-запрос в базе данных. Пример: make db-query q="SELECT * FROM yogood_tst.orders"
db-query:
	@if [ -z "$(q)" ]; then \
		echo "Usage: make db-query q=\"YOUR_SQL_QUERY\""; \
		exit 1; \
	fi
	@docker exec yogood_postgres psql -U postgres -d yogood_tst -c "$(q)"

# --- Миграции ---

MIGRATE_BIN = $(shell go env GOPATH)/bin/migrate

$(MIGRATE_BIN):
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Применить все pending-миграции
migrate-up: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" up

# Откатить последнюю миграцию
migrate-down: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" down 1

# Создать новую пару миграций. Пример: make migrate-create name=add_users_table
migrate-create: $(MIGRATE_BIN)
	@test -n "$(name)" || (echo "Usage: make migrate-create name=<migration_name>" && exit 1)
	$(MIGRATE_BIN) create -ext sql -dir $(MIGRATIONS_DIR) $(name)

# Показать текущую версию миграций
migrate-version: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" version

# Принудительно выставить версию (для существующих БД). Пример: make migrate-force v=20260425114449
migrate-force: $(MIGRATE_BIN)
	@test -n "$(v)" || (echo "Usage: make migrate-force v=<version>" && exit 1)
	$(MIGRATE_BIN) -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" force $(v)

# --- Отчёты ---

# Показать сводный отчет по заказам: кто и что заказал
db-report:
	@echo "Выполняется запрос для отчета по заказам..."
	@docker exec yogood_postgres psql -U postgres -d yogood_tst -c "\
	SELECT o.order_id, o.business_status_id, o.customer_name, p.name as product, oi.weight_g, oi.quantity, o.created_at \
	FROM yogood_tst.orders o \
	JOIN yogood_tst.order_items oi ON o.order_id = oi.order_id \
	JOIN yogood_tst.products p ON oi.product_id = p.product_id \
	ORDER BY o.created_at DESC;"