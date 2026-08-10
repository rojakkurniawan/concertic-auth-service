ifneq ($(wildcard .env),)
include .env
export
else
$(warning WARNING: .env file not found! Using .env.example)
include .env.example
export
endif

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

run:
	go run ./cmd/app
.PHONY: run

test:
	go test ./...
.PHONY: test