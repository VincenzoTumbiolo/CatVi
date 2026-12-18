.DEFAULT_GOAL := help
.SHELLFLAGS := -eu -o pipefail -c
SHELL := bash

NPM ?= npm
GO ?= go
ENV_FILE ?= $(HOME)/Documents/Work/Personal/_config/catvi/PROD_ENV_FILE_EU_CENTRAL_1.env

.PHONY: help install dev build lint test infra-lint infra-test infra-preview

help: ## Mostra i target disponibili
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  %-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Installa le dipendenze dal lockfile
	cd frontend && $(NPM) ci

dev: ## Sito su http://localhost:5173
	cd frontend && $(NPM) run dev

build: ## Type-check e build in frontend/dist, compila il programma Pulumi
	cd frontend && $(NPM) run build
	cd infrastructure && $(GO) build -o /dev/null .

lint: infra-lint ## ESLint, Prettier, vue-tsc e lint dell'infrastruttura
	cd frontend && $(NPM) run lint && $(NPM) run typecheck

test: infra-test ## Test Vitest e test del programma Pulumi (con mock, senza AWS)
	cd frontend && $(NPM) test

infra-lint: ## gofmt, go vet e golangci-lint (se installato) del programma Pulumi
	@test -z "$$(gofmt -l infrastructure)" || (gofmt -l infrastructure && exit 1)
	cd infrastructure && $(GO) vet ./...
	@if command -v golangci-lint >/dev/null; then cd infrastructure && golangci-lint run ./...; fi

infra-test: ## Test del programma Pulumi con i mock (nessun accesso AWS)
	cd infrastructure && $(GO) test ./...

infra-preview: ## pulumi preview con l'env file: solo lettura (servono AWS_PROFILE=vtech, PULUMI_BUCKET e PULUMI_CONFIG_PASSPHRASE)
	@test -n "$${AWS_PROFILE:-}" -a -n "$${PULUMI_BUCKET:-}" || (echo "Imposta AWS_PROFILE=vtech e PULUMI_BUCKET" && exit 1)
	@test "$$AWS_PROFILE" != default || (echo "Indica il profilo esplicito dell'account: AWS_PROFILE=vtech" && exit 1)
	set -a && . '$(abspath $(ENV_FILE))' && set +a && cd infrastructure && \
		PULUMI_BACKEND_URL="s3://$$PULUMI_BUCKET" pulumi preview --stack "organization/catvi-site/$$SITE_PREFIX"
