SWAG_VERSION := v1.16.4
-include .env
export

.PHONY: dev build test vet swag tidy migrate-diff migrate migrate-status check-atlas

dev:
	go run ./cmd/api

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/api ./cmd/api

TEST_DB_URL ?= $(DB_URL)

test:          ## integration tests use TEST_DB_URL (defaults to DB_URL); each test gets its own schema
	TEST_DB_URL="$(TEST_DB_URL)" go test ./... -race -count=1

vet:
	go vet ./...

swag:
	go run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION) init -g cmd/api/main.go -o docs --parseInternal --outputTypes go,json,yaml

tidy:
	go mod tidy

check-atlas:
	@command -v atlas >/dev/null || (echo "atlas CLI not found: brew install ariga/tap/atlas  (or curl -sSf https://atlasgo.sh | sh)" && exit 1)

migrate-diff: check-atlas
	@test -n "$(name)" || (echo "usage: make migrate-diff name=<migration_name>" && exit 1)
	atlas migrate diff $(name) --env gorm

migrate: check-atlas
	atlas migrate apply --env gorm

migrate-status: check-atlas
	atlas migrate status --env gorm
