.PHONY: run up down test tidy

tidy:
	go mod tidy

run:
	go run ./cmd/server

up:
	docker compose up --build -d

down:
	docker compose down

test:
	go test ./...
