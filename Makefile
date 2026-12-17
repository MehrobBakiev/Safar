SHELL := /bin/bash
export GOPATH ?= $(CURDIR)/.cache/go
export GOCACHE ?= $(CURDIR)/.cache/go-build
export GOTOOLCHAIN := go1.27.4
.PHONY: init up down migrate seed gen test lint build e2e archive demo-link demo-server demo-stop
demo-link:
	python3 scripts/publish-demo.py
demo-server:
	python3 scripts/publish-demo.py --tailscale
demo-stop:
	python3 scripts/publish-demo.py --stop
init:
	python3 scripts/init-env.py
up: init
	docker compose up --build -d
down:
	docker compose down
migrate:
	docker compose run --rm api /app/migrate
seed:
	docker compose run --rm api /app/seed
gen:
	cd backend && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
	cd backend && go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.2 --config api/oapi-codegen.yaml api/openapi.yaml
	cd frontend && npx openapi-typescript ../backend/api/openapi.yaml -o lib/api/schema.ts
test:
	cd backend && go test ./...
	cd frontend && npm test
lint:
	cd backend && go vet ./...
	@test -z "$$(cd backend && gofmt -l $$(find . -name '*.go'))" || (echo 'Run gofmt on backend'; exit 1)
	cd frontend && npm run lint
build:
	cd backend && go build ./cmd/...
	cd frontend && npm run build
e2e:
	cd frontend && npm run test:e2e
archive:
	python3 scripts/package.py
