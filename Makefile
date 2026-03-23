APP_NAME = bot
MAIN_GO = cmd/${APP_NAME}/main.go
BINARY_NAME = build/binary/${APP_NAME}

.PHONY:	run build lint format test cover 

run: build
	${GO} version
	./${BINARY_NAME}

build:
	${GO} build -o ${BINARY_NAME} ${MAIN_GO}