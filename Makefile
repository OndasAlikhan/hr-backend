.PHONY: up down logs build migrate-create tidy generate test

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

test: generate
	go test ./...
