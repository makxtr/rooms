-include .env
export

MIGRATE = go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1 -path backend/migrations -database "$(DATABASE_URL)"

.PHONY: run dev test lint fmt check up db logs down migrate-up migrate-down migrate-version migrate-force migrate-create database-url generate web-install web-check

run:
	cd backend && go run ./cmd/app

dev: db migrate-up
	@trap 'kill 0' INT TERM EXIT; \
	(cd backend && go run ./cmd/app) & \
	(cd web && npm run dev) & \
	wait

test:
	cd backend && go test -race ./...

lint:
	cd backend && golangci-lint run

fmt:
	cd backend && golangci-lint fmt

check: lint test

up:
	docker compose up -d --wait --build

db:
	docker compose up -d --wait postgres

logs:
	docker compose logs -f app

down:
	docker compose down

migrate-up: database-url
	$(MIGRATE) up

migrate-down: database-url
	$(MIGRATE) down 1

migrate-version: database-url
	$(MIGRATE) version

migrate-force: database-url
	@test -n "$(version)" || { echo "usage: make migrate-force version=1"; exit 1; }
	$(MIGRATE) force $(version)

migrate-create:
	@test -n "$(name)" || { echo "usage: make migrate-create name=add_something"; exit 1; }
	$(MIGRATE) create -ext sql -dir backend/migrations -seq $(name)

database-url:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL is not set, example: postgres://rooms:rooms@localhost:5432/rooms?sslmode=disable"; exit 1; }

generate:
	cd web && npm run generate

web-install:
	cd web && npm install

web-check:
	cd web && npm run typecheck && npm test && npm run build
