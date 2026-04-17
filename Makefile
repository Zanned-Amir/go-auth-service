# -------------------------
# Project settings
# -------------------------
APP_NAME := go-auth-service

DB_NAME := auth_service_db
DB_USER := admin
DB_PASS := admin2026
DB_HOST := localhost
DB_PORT := 5432

DATABASE_URL := postgresql://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

MIGRATIONS_DIR := db/migrations
SCHEMA_FILE := db/schema.sql
TARGET_DB := auth_service_target

# -------------------------
# Tools
# -------------------------
GOOSE := goose
SQLC := sqlc
MIGRA := migra
DOCKER := docker compose

# -------------------------
# Docker
# -------------------------
up:
	$(DOCKER) up -d

down:
	$(DOCKER) down

logs:
	$(DOCKER) logs -f

ps:
	$(DOCKER) ps

# -------------------------
# Database helpers
# -------------------------
db-shell:
	psql "$(DATABASE_URL)"

db-create-target:
	createdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(TARGET_DB) || true

db-drop-target:
	dropdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(TARGET_DB) || true

# -------------------------
# Migrations
# -------------------------
migrate-new:
ifndef NAME
	$(error Usage: make migrate-new NAME=your_migration_name)
endif
	$(GOOSE) -dir $(MIGRATIONS_DIR) create $(NAME) sql

migrate-up:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

migrate-reset:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" reset

migrate-status:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

# -------------------------
# Migra diff
# -------------------------
schema-diff: db-create-target
	psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(TARGET_DB) -f $(SCHEMA_FILE)
	$(MIGRA) "$(DATABASE_URL)" "postgresql://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(TARGET_DB)" > $(MIGRATIONS_DIR)/diff.sql

# -------------------------
# Code generation
# -------------------------
generate:
	$(SQLC) generate

# -------------------------
# Run
# -------------------------
run:
	go run ./cmd/api/main.go

run-dev:
	air

build:
	go build -o bin/api ./cmd/api/*.go

build-linux:
	GOOS=linux GOARCH=amd64 go build -o bin/api ./cmd/api/*.go

build-docker:
	docker build -t $(APP_NAME):latest .

# -------------------------
# Dev flow (with compose + migrations + generate + run-dev)
# -------------------------
dev: up migrate-up generate run-dev

dev-noweb: up migrate-up generate run

.PHONY: run run-dev build build-linux build-docker dev dev-noweb