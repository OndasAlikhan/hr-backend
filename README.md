# hr-backend

Базовый Go-сервис: gin (HTTP), sqlx + postgres, cron (джобы).

## Структура

```
cmd/app            точка входа, сборка зависимостей, graceful shutdown
internal/domain    доменные модели
internal/adapter   repo на sqlx
internal/usecase   бизнес-логика (base.go + port.go)
internal/handlers  gin-хендлеры, роуты в router.go
internal/cron      джобы на robfig/cron
internal/docs      openapi.yaml, вшит через go:embed
internal/config    чтение env
migrations         sql-миграции (goose), вшиты через go:embed
```

## Запуск

```sh
make up      # поднять db + migrate + app в docker compose
make logs    # логи приложения
make down    # остановить
```

- HTTP: http://localhost:8080
- Postgres: localhost:5432 (postgres/postgres, db hr)

## Эндпоинты

```
GET  /health
GET  /swagger             Swagger UI
GET  /openapi.yaml        OpenAPI спека
POST /api/v1/users        {"name":"...","email":"..."}
GET  /api/v1/users

POST   /api/v1/articles       {"title":"...","content":"..."}
GET    /api/v1/articles
GET    /api/v1/articles/:id
PUT    /api/v1/articles/:id   {"title":"...","content":"..."}
DELETE /api/v1/articles/:id
```

## Разработка

```sh
make generate                     # go generate (moq-моки)
make test                         # go generate + go test ./...
make migrate-create name=add_foo  # создать новую goose-миграцию
```

Миграции (goose) применяются автоматически при старте приложения —
вшиты в бинарь через `go:embed`, отдельный контейнер не нужен.
Для `make migrate-create` нужен goose CLI:
`go install github.com/pressly/goose/v3/cmd/goose@latest`.

Моки генерируются через moq (`go install github.com/matryer/moq@latest`).

## Env

| Переменная     | По умолчанию                                                        | Описание          |
|----------------|--------------------------------------------------------------------|-------------------|
| `HTTP_PORT`    | `8080`                                                             | порт HTTP-сервера |
| `POSTGRES_DSN` | `postgres://postgres:postgres@localhost:5432/hr?sslmode=disable`  | строка подключения |
| `CRON_SPEC`    | `@every 1m`                                                        | расписание джобы  |
