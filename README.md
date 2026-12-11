# hr-backend

Бэкенд блога на Go: gin (HTTP), sqlx + postgres, goose (миграции).
Гость читает опубликованные статьи и профили авторов. В админке работают
пользователи с ролями `author` и `super-admin`.

## Структура

```
cmd/app            точка входа, сборка зависимостей, graceful shutdown
internal/domain    доменные модели, роли, ошибки
internal/auth      разбор JWT, валидаторы (demo/production), authenticator
internal/adapter   repo на sqlx
internal/usecase   бизнес-логика (base.go + port.go + article.go + author.go)
internal/handlers  gin-хендлеры, middleware, роуты в router.go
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
- Swagger UI: http://localhost:8080/swagger
- Postgres: localhost:5432 (postgres/postgres, db hr)

## Аутентификация

Админские маршруты `/admin/*` требуют `Authorization: Bearer <token>`.

- `AUTH_MODE=demo` — заглушка проверки токена: подпись не проверяется,
  `sub` и роли берутся прямо из переданного JWT. Только для демо с тестовыми
  данными.
- `AUTH_MODE=production` — подпись access-токена проверяется по JWKS Keycloak
  (`KEYCLOAK_JWKS_URL`), проверяется срок действия.

В обоих режимах `sub` (UUID) используется как `keycloak_user_id`, а роли
берутся из `resource_access[KEYCLOAK_CLIENT_ID].roles`.

## Эндпоинты

Публичные (без аутентификации):

```
GET /articles                 ?page&page_size
GET /articles/{slug}
GET /authors/{id}
GET /authors/{id}/articles    ?page&page_size
```

Админка (`author`, `super-admin`):

```
GET   /admin/articles              ?page&page_size&status&author_id
POST  /admin/articles
GET   /admin/articles/{id}
PATCH /admin/articles/{id}
POST  /admin/articles/{id}/publish
POST  /admin/articles/{id}/unpublish
POST  /admin/articles/{id}/archive
GET   /admin/authors/me
PATCH /admin/authors/me
```

Админка (только `super-admin`):

```
GET   /admin/authors               ?page&page_size
GET   /admin/authors/{id}
PATCH /admin/authors/{id}
```

Служебные: `GET /health`, `GET /swagger`, `GET /openapi.yaml`.

## Разработка

```sh
make generate                     # go generate (moq-моки для repo-интерфейсов)
make migrate-create name=add_foo  # создать новую goose-миграцию
```

Миграции (goose) применяются автоматически при старте приложения —
вшиты в бинарь через `go:embed`, отдельный контейнер не нужен.
Для `make migrate-create` нужен goose CLI:
`go install github.com/pressly/goose/v3/cmd/goose@latest`.

Контракт API описан в `internal/docs/openapi.yaml` и отдаётся на `/swagger`.

## Env

| Переменная           | По умолчанию                                                     | Описание                                   |
|----------------------|------------------------------------------------------------------|--------------------------------------------|
| `HTTP_PORT`          | `8080`                                                           | порт HTTP-сервера                          |
| `POSTGRES_DSN`       | `postgres://postgres:postgres@localhost:5432/hr?sslmode=disable` | строка подключения к postgres              |
| `AUTH_MODE`          | `demo`                                                           | `demo` или `production`                    |
| `KEYCLOAK_CLIENT_ID` | `blog-admin`                                                     | client в `resource_access` для ролей       |
| `KEYCLOAK_JWKS_URL`  | (пусто)                                                          | URL JWKS Keycloak для `production`-режима   |
