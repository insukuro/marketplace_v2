#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

# Версии плагинов закреплены в секции tool файла go.mod.
tools=$(mktemp -d)
trap 'rm -rf "$tools"' EXIT
GOBIN="$tools" go install tool
export PATH="$tools:$PATH"
gateway=$(go list -m -f '{{.Dir}}' github.com/grpc-ecosystem/grpc-gateway/v2)

mkdir -p internal/pb/swagger
protoc -I api -I "$gateway" \
  --go_out=internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=internal/pb --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=internal/pb --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out=internal/pb/swagger --openapiv2_opt=openapi_naming_strategy=simple \
  api/inventory/inventory.proto api/orders/orders.proto
