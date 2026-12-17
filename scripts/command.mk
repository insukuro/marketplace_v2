.PHONY: generate-api
generate-api:
	@bash ./scripts/generate.sh

.PHONY: up
up:
	docker compose build
	docker compose up --no-build --pull never --wait

.PHONY: up-local
up-local:
	@set -eu; \
	dest=$$(mktemp -d); \
	trap 'rm -r "$$dest"' EXIT; \
	cp config.docker.yaml "$$dest/"; \
	for app in inventory order; do \
		CGO_ENABLED=0 GOOS=linux go build -o "$$dest/service" "./cmd/$${app}_app"; \
		docker build -f Dockerfile.local -t "marketplace-v2/$$app-service:local" "$$dest"; \
	done
	docker compose up --no-build --wait

.PHONY: down
down:
	docker compose down

COVERAGE_FILE ?= coverage.out

.PHONY: cov
cov:
	@set -eu; \
	raw=$$(mktemp); \
	trap 'rm -f "$$raw"' EXIT; \
	go test -race -coverprofile="$$raw" -covermode=atomic ./...; \
	awk 'NR == 1 || $$1 !~ /\/internal\/pb\// { print }' "$$raw" > "$(COVERAGE_FILE)"
	go tool cover -func=$(COVERAGE_FILE) | tail -1 | awk '{ print; percent=$$NF; sub(/%$$/, "", percent); if (percent+0 < 50) exit 1; checked=1 } END { if (!checked) exit 1 }'

.PHONY: mock
mock:
	mockery

.PHONY: test
test:
	go test ./...

.PHONY: race
race:
	go test -race ./...

.PHONY: run-inventory
run-inventory:
	go run ./cmd/inventory_app

.PHONY: run-order
run-order:
	go run ./cmd/order_app
