# BettaGate developer targets
APP_NAME       := bettagate
CMD_DIR        := ./cmd/bettagate
BIN_DIR        := ./bin
BIN            := $(BIN_DIR)/$(APP_NAME)

export DATABASE_URL ?= postgres://bettagate:bettagate@localhost:5432/bettagate?sslmode=disable

MIGRATE_TOOL   ?= goose
MIGRATIONS_DIR ?= ./migrations

GO             ?= go
GOTEST         ?= $(GO) test -count=1
GOFLAGS        ?=
LDFLAGS        ?= -s -w

.PHONY: help run dev build test verify-attribution verify-e2e tidy fmt fmt-check hooks migrate compose-up compose-down compose-logs docker-up docker-down clean

help:
	@echo "BettaGate Makefile Commands:"
	@echo "  make run          - Run Go gateway backend locally"
	@echo "  make dev          - Run Go backend and Web dashboard"
	@echo "  make build        - Compile Go binary to bin/bettagate"
	@echo "  make test         - Run all backend Go tests"
	@echo "  make verify-attribution - Run end-to-end attribution/budget/failover verification (compose stack)"
	@echo "  make tidy         - Run go mod tidy"
	@echo "  make fmt          - Format all Go files with gofmt"
	@echo "  make fmt-check    - Fail if any Go file is not gofmt-formatted (CI check)"
	@echo "  make hooks        - Install git pre-commit hook (gofmt check on staged files)"
	@echo "  make migrate      - Run Goose database migrations"
	@echo "  make compose-up   - Start Postgres + Redis + Gateway via docker-compose"
	@echo "  make compose-down - Stop docker-compose containers"
	@echo "  make clean        - Remove build artifacts"

run:
	$(GO) run $(GOFLAGS) $(CMD_DIR)

dev:
	@echo "==> Starting BettaGate Backend & Web Dashboard..."
	$(GO) run $(GOFLAGS) $(CMD_DIR)

build:
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) $(CMD_DIR)

test:
	$(GOTEST) $(GOFLAGS) ./...

verify-attribution:
	$(GO) test $(GOFLAGS) ./tests/verify/... -count=1 -v

verify-e2e: verify-attribution

tidy:
	$(GO) mod tidy

fmt:
	gofmt -w $(shell find . -name '*.go' -not -path './web/*')

fmt-check:
	./scripts/check-gofmt.sh

hooks:
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit scripts/check-gofmt.sh scripts/check-gofmt-staged.sh
	@echo "Git hooks installed (core.hooksPath=.githooks)"

migrate:
	@echo "==> migrate up"
	@command -v goose >/dev/null 2>&1 || { echo "install goose: go install github.com/pressly/goose/v3/cmd/goose@latest"; exit 1; }
	goose -dir "$(MIGRATIONS_DIR)" postgres "$(DATABASE_URL)" up

compose-up:
	docker-compose up -d

docker-up: compose-up

compose-down:
	docker-compose down

docker-down: compose-down

compose-logs:
	docker-compose logs -f

clean:
	rm -rf $(BIN_DIR)
