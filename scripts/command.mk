.PHONY: generate-api
generate-api:
	@./scripts/generate.sh

.PHONY: up
up:
	docker compose up -d --build

.PHONY: up-local
up-local:
	@set -eu; \
	dest=$$(mktemp -d); \
	trap 'rm -r "$$dest"' EXIT; \
	cp config.docker.yaml "$$dest/"; \
	cp -R internal/pb/swagger "$$dest/"; \
	for app in inventory order; do \
		CGO_ENABLED=0 GOOS=linux GOPROXY=off go build -o "$$dest/service" "./cmd/$${app}_app"; \
		docker build -f Dockerfile.local -t "marketplace-$$app-service" "$$dest"; \
	done
	docker compose -p marketplace up -d --no-build

.PHONY: down
down:
	docker compose down

.PHONY: cov
cov:
	go test -cover ./... 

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
