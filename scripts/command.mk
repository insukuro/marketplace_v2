.PHONY: generate-api
generate-api:
	@./scripts/generate.sh

.PHONY: up
up:
	docker compose up -d --build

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
