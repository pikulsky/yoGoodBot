APP_NAME = bot
MAIN_GO = cmd/${APP_NAME}/main.go
BINARY_NAME = build/binary/${APP_NAME}

.PHONY:	run build lint format test cover db-up db-down db-logs db-reset dev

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