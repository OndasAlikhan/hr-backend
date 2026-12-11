.PHONY: up down logs build migrate-create tidy generate swagger test

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f app

build:
	docker compose build

migrate-create:
	goose -dir migrations create $(name) sql

tidy:
	go mod tidy

generate:
	go generate ./...

swagger:
	go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/app/main.go -o internal/docs --outputTypes yaml --parseDependency --parseInternal

test: generate
	go test ./...
