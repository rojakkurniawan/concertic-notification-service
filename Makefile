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
	@echo   make compose-up       Build and start application stack
	@echo   make compose-down     Stop application stack
	@echo   make compose-logs     Follow container logs
	@echo   make compose-ps       Show container status
	@echo   make compose-up-deps  Start Mailpit
	@echo   make deps             Tidy and verify dependencies
	@echo   make format           Format Go source files
	@echo   make build            Build application
	@echo   make run              Run application locally
.PHONY: help

compose-up:
	docker compose up --build -d --wait app
.PHONY: compose-up

compose-up-deps:
	docker compose up -d mailpit
.PHONY: compose-up-deps

compose-down:
	docker compose down --remove-orphans
.PHONY: compose-down

compose-logs:
	docker compose logs -f mailpit app
.PHONY: compose-logs

compose-ps:
	docker compose ps -a
.PHONY: compose-ps

deps:
	go mod tidy
	go mod verify
.PHONY: deps

format:
	go fmt ./...
.PHONY: format

build:
	go build -o concertic-notification-service.exe ./app
.PHONY: build

run: deps
	go run ./app
.PHONY: run
