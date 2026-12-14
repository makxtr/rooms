# Rooms

Анонимный real-time чат. Бэкенд — Go (модульный монолит, clean architecture, DDD-lite),
фронтенд — React + TypeScript.

Проект переписывается с прототипа на Phoenix. Прежняя версия лежит в `legacy/` и под тегом
`legacy-elixir`.

## Запуск

    cp .env.example .env
    make web-install   # один раз
    make dev           # Postgres в Docker, миграции, backend :8080 + frontend :5173

## Команды

    make up            # всё в контейнерах: Postgres, миграции, backend
    make down          # остановить контейнеры
    make check         # golangci-lint + go test -race
    make generate      # TS-типы из api/openapi.yaml
    make web-check     # typecheck + vitest + build

Нужны: Go ≥ 1.27, Node 26 (web/.nvmrc), golangci-lint 2.13, Docker.
