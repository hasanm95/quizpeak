.PHONY: run build fmt vet test lint smoke seed-load loadtest migrate up down

VUS ?= 100
START_JITTER ?= 5
BASE_URL ?= http://localhost:8080

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

fmt:
	gofmt -w ./cmd ./internal

vet:
	go vet ./...

test:
	go test ./...

smoke:
	./scripts/smoke.sh

seed-load:
	go run ./cmd/seed

loadtest: seed-load
	k6 run -e BASE_URL=$(BASE_URL) -e VUS=$(VUS) -e START_JITTER=$(START_JITTER) loadtest/scenario.js

lint:
	golangci-lint run

migrate:
	docker compose run --rm migrate

up:
	docker compose up --build

down:
	docker compose down
