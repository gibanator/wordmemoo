DATABASE_URL := postgres://wordmemoo:wordmemoo@localhost:5432/wordmemoo?sslmode=disable
MIGRATE_DATABASE_URL := postgres://wordmemoo:wordmemoo@db:5432/wordmemoo?sslmode=disable&x-migrations-table=golang_migrate_schema_migrations
DB_SERVICE := db

.PHONY: help db-up db-down db-status db-logs migrate migrate-version backend cli health test

help:
	@printf '%s\n' \
		'Targets:' \
		'  make db-up      Start local PostgreSQL' \
		'  make db-down    Stop local PostgreSQL' \
		'  make db-status  Show database container status' \
		'  make db-logs    Follow database logs' \
		'  make migrate    Apply migrations with golang-migrate' \
		'  make migrate-version  Show current migration version' \
		'  make backend    Run the backend with the local DATABASE_URL' \
		'  make cli        Run the interactive CLI app' \
		'  make health     Check backend health' \
		'  make test       Run backend tests'

db-up:
	docker compose up -d $(DB_SERVICE)

db-down:
	docker compose down

db-status:
	docker compose ps $(DB_SERVICE)

db-logs:
	docker compose logs -f $(DB_SERVICE)

migrate: db-up
	docker compose run --rm migrate -path=/migrations -database '$(MIGRATE_DATABASE_URL)' up

migrate-version: db-up
	docker compose run --rm migrate -path=/migrations -database '$(MIGRATE_DATABASE_URL)' version

backend:
	cd backend && AUTO_MIGRATE=false DATABASE_URL='$(DATABASE_URL)' go run ./cmd/server

cli:
	cd cli && go run ./cmd/wordmemoo

health:
	curl -sS http://localhost:8080/health

test:
	cd backend && go test ./...
	cd cli && go test ./...
