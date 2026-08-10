ifneq ($(wildcard .env),)
include .env
export
else
$(warning WARNING: .env file not found! Using .env.example)
include .env.example
export
endif

help:
	@echo Available commands:
	@echo   make compose-up       Start database container
	@echo   make compose-down     Stop Docker Compose services
	@echo   make compose-logs     Follow database logs
	@echo   make migrate-create   Create migration file
	@echo   make migrate-status   Show migration status
	@echo   make migrate-up       Apply pending migrations
	@echo   make migrate-down     Roll back latest migration
	@echo   make openapi          Generate OpenAPI documentation
	@echo   make deps             Tidy and verify dependencies
	@echo   make format           Format Go source files
	@echo   make build            Build application
	@echo   make run              Run application
.PHONY: help

compose-up:
	docker compose up -d --wait db
.PHONY: compose-up

compose-down:
	docker compose down --remove-orphans
.PHONY: compose-down

compose-logs:
	docker compose logs -f db
.PHONY: compose-logs

migrate-create:
	go tool goose create $(name) sql
.PHONY: migrate-create

migrate-status:
	go tool goose status
.PHONY: migrate-status

migrate-up:
	go tool goose up
.PHONY: migrate-up

migrate-down:
	go tool goose down
.PHONY: migrate-down

openapi:
	go tool swag init -g router.go -d internal/controller/restapi,internal/entity --parseInternal --v3.1 --outputTypes json,yaml
.PHONY: openapi

deps:
	go mod tidy
	go mod verify
.PHONY: deps

format:
	go fmt ./...
.PHONY: format

build:
	go build -o concertic-auth-service.exe ./cmd/app
.PHONY: build

run: deps openapi
	go run ./cmd/app
.PHONY: run