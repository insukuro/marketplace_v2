.PHONY: generate-api
generate-api:
	@./scripts/generate.sh

.PHONY: up
up:
	podman-compose up -d

.PHONY: down
down:
	podman-compose down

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
	configPath=config.yaml go run ./cmd/inventory

.PHONY: run-order
run-order:
	configPath=config.yaml go run ./cmd/order
