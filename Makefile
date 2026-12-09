.PHONY: run build docker-up docker-down tidy

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

tidy:
	go mod tidy