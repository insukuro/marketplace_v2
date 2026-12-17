.PHONY: generate-api
generate-api:
	@./scripts/generate.sh

.PHONY: up
up:
	docker compose -p marketplace up -d --build

.PHONY: up-local
up-local:
	@set -eu; \
	dest=$$(mktemp -d); \
	trap 'rm -r "$$dest"' EXIT; \
	cp config.docker.yaml "$$dest/"; \
	cp -R internal/pb/swagger "$$dest/"; \
	for app in inventory order; do \
		CGO_ENABLED=0 GOOS=linux go build -o "$$dest/service" "./cmd/$${app}_app"; \
		docker build -f Dockerfile.local -t "marketplace-v2/$$app-service:local" "$$dest"; \
	done
	docker compose -p marketplace up -d --no-build

.PHONY: down
down:
	docker compose -p marketplace down

COVERAGE_FILE ?= coverage.out

.PHONY: cov
cov:
	@set -eu; \
	raw=$$(mktemp); \
	trap 'rm -f "$$raw"' EXIT; \
	GOTOOLCHAIN=go1.25.1 go test -race -coverprofile="$$raw" -covermode=atomic ./...; \
	awk 'NR == 1 || $$1 !~ /\/internal\/pb\// { print }' "$$raw" > "$(COVERAGE_FILE)"
	GOTOOLCHAIN=go1.25.1 go tool cover -func=$(COVERAGE_FILE) | tail -1 | awk '{ print; percent=$$NF; sub(/%$$/, "", percent); if (percent+0 < 50) exit 1; checked=1 } END { if (!checked) exit 1 }'

.PHONY: mock
mock:
	mockery

.PHONY: race
race:
	go test -race ./...

.PHONY: run-inventory
run-inventory:
	configPath=config.yaml go run ./cmd/inventory_app

.PHONY: run-order
run-order:
	configPath=config.yaml go run ./cmd/order_app
