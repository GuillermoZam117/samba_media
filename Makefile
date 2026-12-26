# Samba Media — comandos de desarrollo local.
# Requiere: Go >= 1.26, Docker + Docker Compose, curl y jq (smoke).

SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

POSTGRES_USER ?= postgres
POSTGRES_PASSWORD ?= postgres
POSTGRES_DB ?= samba_media
POSTGRES_DEV_PORT ?= 55432
APP_DB_PASSWORD ?= samba_app_dev_password

ADMIN_DSN ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@127.0.0.1:$(POSTGRES_DEV_PORT)/$(POSTGRES_DB)?sslmode=disable
APP_DSN ?= postgres://samba_app:$(APP_DB_PASSWORD)@127.0.0.1:$(POSTGRES_DEV_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: help bootstrap migrate migrate-status seed api build test test-integration test-cover lint openapi generate smoke validate vuln clean

help: ## Muestra esta ayuda
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

bootstrap: ## Levanta PostgreSQL dev (127.0.0.1:55432), migra, habilita samba_app y siembra datos demo
	./scripts/bootstrap.sh

migrate: ## Aplica migraciones embebidas y habilita login de samba_app
	APP_DB_PASSWORD="$(APP_DB_PASSWORD)" go run ./cmd/migrate -dsn "$(ADMIN_DSN)" -ensure-app-login -app-password "$(APP_DB_PASSWORD)"

migrate-status: ## Muestra versión actual y última de migraciones
	go run ./cmd/migrate -dsn "$(ADMIN_DSN)" -status

seed: ## Aplica seed determinista de desarrollo (rechaza APP_ENV=production)
	APP_ENV=development go run ./cmd/seed -dsn "$(ADMIN_DSN)"

api: ## Ejecuta la API localmente en 127.0.0.1:18081 con el rol samba_app
	./scripts/dev-api.sh

build: ## Compila binarios en bin/
	mkdir -p bin
	go build -trimpath -o bin/api ./cmd/api
	go build -trimpath -o bin/migrate ./cmd/migrate
	go build -trimpath -o bin/seed ./cmd/seed
	go build -trimpath -o bin/openapi-check ./cmd/openapi-check
	go build -trimpath -o bin/samba-agent ./agent/cmd/samba-agent

test: ## Ejecuta tests unitarios (sin base de datos)
	go test -count=1 ./...

test-integration: ## Ejecuta tests integration/contract contra PostgreSQL real (-p 1)
	go test -tags=integration -p 1 -count=1 ./...

test-cover: ## Ejecuta todos los tests con perfil de cobertura en /tmp/opencode/cover.out
	mkdir -p /tmp/opencode
	go test -tags=integration -p 1 -count=1 -coverprofile=/tmp/opencode/cover.out ./...
	go tool cover -func=/tmp/opencode/cover.out | tail -1

vuln: ## Escanea vulnerabilidades conocidas en dependencias (govulncheck)
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

lint: ## Verifica gofmt y go vet (incluye build tag integration)
	@UNFORMATTED="$$(find . -path ./references -prune -o -name '*.go' -print0 | xargs -0 gofmt -l)"; \
	if [[ -n "$$UNFORMATTED" ]]; then echo "gofmt required for:" >&2; echo "$$UNFORMATTED" >&2; exit 1; fi
	go vet ./...
	go vet -tags=integration ./...

openapi: ## Valida OpenAPI, ejemplos y compatibilidad con baseline
	go run ./cmd/openapi-check

generate: ## Regenera el cliente Go tipado desde openapi/v1.yaml y valida
	./scripts/generate.sh

smoke: ## Ejecuta smoke de la API (auto-arranca la API local si no está levantada)
	./scripts/smoke.sh

validate: ## Validación completa local: lint + OpenAPI + unit + integration
	./scripts/validate.sh

clean: ## Limpia artefactos locales de build
	rm -rf bin
