.DEFAULT_GOAL := help
export OPEN_TAG_UID := $(shell id -u)
export OPEN_TAG_GID := $(shell id -g)
DC := docker compose
GO := $(DC) run --rm -T gotools
NODE := $(DC) run --rm -T nodetools
FULL := --profile auth --profile monitoring --profile analytics
GOOSE := $(GO) goose -dir database/postgres/migrations
WEB := dashboard admin docs

.PHONY: help doctor setup dev dev-full dev-web dev-api dev-ingestion infra status logs stop \
        migrate migrate-status seed generate lint format typecheck test test-integration \
        test-e2e load-test build check
help:
	@echo 'Start with make doctor, make setup, make dev and make status. See docs/development/local.md.'

doctor:
	@git --version
	@docker version --format 'Docker {{.Server.Version}}'
	@docker compose version
	@docker buildx version
	@if command -v go >/dev/null && ! go version 2>/dev/null | grep -q 'go1.26\.'; then echo 'Host go is not Go 1.26. Using containerized toolchain.'; fi

setup: doctor
	sh scripts/setup.sh
	$(DC) --profile tools config -q
	$(DC) build gotools nodetools
	$(GO) go version
	$(NODE) pnpm --version
	$(NODE) pnpm install --frozen-lockfile

dev:
	$(DC) up -d --wait --build

dev-full:
	OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318 $(DC) $(FULL) up -d --wait --build

dev-web:
	$(DC) up -d --wait --build $(WEB)

dev-api:
	$(DC) up -d --wait --build api

dev-ingestion:
	$(DC) build api
	$(DC) up -d --wait ingestion

infra:
	$(DC) up -d --wait postgres redis nats

status:
	$(DC) --profile '*' ps --all

logs:
	$(DC) --profile '*' logs -f --tail=100

stop:
	$(DC) --profile '*' down

migrate migrate-status: infra
	$(GOOSE) $(if $(filter migrate,$@),up,status)

seed: migrate
	$(DC) exec -T postgres sh -c 'psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"' < database/postgres/seeds/development.sql

generate:
	$(DC) run --rm -T sqlc -f database/postgres/sqlc.yaml generate
	$(NODE) pnpm generate

lint:
	$(GO) sh -ec 'test -z "$$(gofmt -l internal services tests)" && go vet ./...'
	$(NODE) pnpm lint

format:
	$(GO) gofmt -w internal services tests
	$(NODE) pnpm format

typecheck:
	$(NODE) pnpm typecheck

test:
	$(GO) go test -race ./...
	$(NODE) pnpm test

test-integration:
	$(GO) go test -tags=integration -count=1 ./tests/integration

test-e2e:
	$(DC) run --rm -T browser

load-test:
	$(DC) run --rm -T k6 run /tests/health.js

build:
	$(DC) build api $(WEB)

check: lint typecheck test build
