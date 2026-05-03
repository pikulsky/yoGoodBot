APP_NAME = bot
MAIN_GO = cmd/${APP_NAME}/main.go
BINARY_NAME = build/binary/${APP_NAME}

.PHONY:	run build lint format test cover db-up db-down db-logs db-reset dev db-psql db-query db-report

run: build
	${GO} version
	./${BINARY_NAME}

build:
	${GO} build -o ${BINARY_NAME} ${MAIN_GO}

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

# Показать сводный отчет по заказам: кто и что заказал
db-report:
	@echo "Выполняется запрос для отчета по заказам..."
	@docker exec yogood_postgres psql -U postgres -d yogood_tst -c "\
	SELECT o.order_id, o.customer_name, p.name as product, oi.weight_g, oi.quantity, o.created_at \
	FROM yogood_tst.orders o \
	JOIN yogood_tst.order_items oi ON o.order_id = oi.order_id \
	JOIN yogood_tst.products p ON oi.product_id = p.product_id \
	ORDER BY o.created_at DESC;"