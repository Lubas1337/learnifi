.PHONY: build test lint run tidy generate migrate-up migrate-down docker-build docker-up docker-down security-check tech-check

APP_NAME := lubax
BUILD_DIR := bin
MAIN_PKG := ./cmd/api
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/lubax?sslmode=disable

build:
	CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PKG)

run:
	go run $(MAIN_PKG)

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy && go mod verify

generate:
	go generate ./...

migrate-up:
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DATABASE_URL)" down

docker-build:
	docker build -f deployments/Dockerfile -t $(APP_NAME) .

docker-up:
	docker compose -f deployments/docker-compose.yml up -d

docker-down:
	docker compose -f deployments/docker-compose.yml down

security-check:
	govulncheck ./...

tech-check:
	@echo "Go: $$(go version)"
	@echo "golangci-lint: $$(golangci-lint --version 2>/dev/null || echo 'not installed')"
	@echo "Docker: $$(docker --version 2>/dev/null || echo 'not installed')"
