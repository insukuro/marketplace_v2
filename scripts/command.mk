.PHONY: generate-api
generate-api:
	@bash ./scripts/generate.sh

.PHONY: up
up:
	docker compose pull --policy missing redis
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

# Демонстрация Redis в локальном Docker Compose
ID ?= 42
DB ?= 0
INTERVAL ?= 2
INVENTORY_URL ?= http://localhost:8081
REDIS_EXEC = docker compose exec -T redis
REDIS_CLI = $(REDIS_EXEC) redis-cli -n "$(DB)" --raw
ITEM_KEY = inventory:item:$(ID)

.PHONY: help redis redis-watch redis-cli redis-monitor redis-stats redis-item redis-demo redis-ping redis-test
help:
	@printf '%s\n' \
	  'make redis                 Все ключи, типы, TTL и значения выбранной БД' \
	  'make redis-all             Содержимое всех непустых БД Redis' \
	  'make redis-watch           Обновление каждые 2 секунды, выход Ctrl+C' \
	  'make redis-monitor         Живой поток команд, выход Ctrl+C' \
	  'make redis-demo ID=42      Два GET товара и проверка кэша в DB 0' \
	  'make redis-item ID=42      Значение и TTL карточки' \
	  'make redis-stats           Базы, количество ключей, попадания и промахи' \
	  'make redis-cli             Интерактивная консоль Redis' \
	  'make redis-ping            Проверить соединение' \
	  'make redis-test            Запустить тесты кэширования' \
	  'make up / up-local / down / test / race / cov / generate-api'

redis-ping:
	@$(REDIS_CLI) PING

redis-cli:
	@docker compose exec redis redis-cli -n "$(DB)"

redis-monitor:
	@docker compose exec redis redis-cli MONITOR

redis-stats:
	@$(REDIS_CLI) INFO keyspace
	@$(REDIS_CLI) INFO stats | grep -E '^keyspace_(hits|misses):'

# Один docker exec на весь снимок. Для текстовых ключей учебного проекта.
redis:
	@$(REDIS_EXEC) sh -ec '\
	  db=$$1; \
	  r() { redis-cli --raw -n "$$db" "$$@"; }; \
	  count=$$(r DBSIZE); \
	  printf "Redis DB %s | Ключей: %s | TTL в секундах\n" "$$db" "$$count"; \
	  if [ "$$count" = 0 ]; then echo "Пусто. Открой GET /inventory/items/42 или запусти make redis-demo"; exit 0; fi; \
	  r --scan | sort -u | while IFS= read -r key; do \
	    kind=$$(r TYPE "$$key"); ttl=$$(r TTL "$$key"); \
	    case "$$ttl" in -2) continue ;; -1) ttl="без срока" ;; esac; \
	    printf "\n%s  [%s]  TTL=%s\n" "$$key" "$$kind" "$$ttl"; \
	    case "$$kind" in \
	      string) r GET "$$key" ;; \
	      hash) r HGETALL "$$key" ;; \
	      list) r LRANGE "$$key" 0 -1 ;; \
	      set) r SMEMBERS "$$key" ;; \
	      zset) r ZRANGE "$$key" 0 -1 WITHSCORES ;; \
	      stream) r XRANGE "$$key" - + ;; \
	      *) echo "Для этого типа используй make redis-cli" ;; \
	    esac; \
	  done' sh "$(DB)"

redis-watch:
	@while :; do \
	  printf '\033[2J\033[H'; date; \
	  $(MAKE) --no-print-directory redis || exit 1; \
	  sleep "$(INTERVAL)"; \
	done

redis-item:
	@printf '%s\n' "$(ITEM_KEY)"
	@$(REDIS_CLI) GET "$(ITEM_KEY)"
	@printf 'TTL (секунды, -2 = ключ отсутствует): '
	@$(REDIS_CLI) TTL "$(ITEM_KEY)"

redis-demo:
	@set -eu; \
	  [ "$(DB)" = 0 ] || { echo "Inventory использует DB 0"; exit 1; }; \
	  echo "До запросов: TTL=-2 означает пустой кэш для товара"; \
	  $(REDIS_CLI) TTL "$(ITEM_KEY)"; \
	  for i in 1 2; do \
	    printf "\nЗапрос %s: GET /inventory/items/%s\n" "$$i" "$(ID)"; \
	    curl -fsS --max-time 10 "$(INVENTORY_URL)/inventory/items/$(ID)"; echo; \
	    ttl=$$($(REDIS_CLI) TTL "$(ITEM_KEY)"); \
	    echo "Redis $(ITEM_KEY) TTL=$$ttl"; \
	    [ "$$ttl" -ge 0 ] || { echo "Карточка не появилась в Redis. Проверь сборку Inventory и REDIS_ADDR."; exit 1; }; \
	  done
	@$(REDIS_CLI) GET "$(ITEM_KEY)"

redis-test:
	TEST_REDIS_ADDR=127.0.0.1:6379 go test -count=1 -v -run '^TestItemCache' ./internal/services/inventory_service

.PHONY: redis-all
redis-all:
	@set -e; \
	  info=$$($(REDIS_CLI) INFO keyspace); \
	  dbs=$$(printf '%s\n' "$$info" | sed -n 's/^db\([0-9][0-9]*\):.*/\1/p'); \
	  if [ -z "$$dbs" ]; then echo "В Redis нет ключей"; fi; \
	  for db in $$dbs; do $(MAKE) --no-print-directory redis DB="$$db"; done

.PHONY: pg-items
pg-items:
	docker compose exec postgres psql -U admin -d marketplace -c "SELECT * FROM items ORDER BY id;"

.PHONY: pg-orders
pg-orders:
	docker compose exec postgres psql -U admin -d marketplace -c "SELECT * FROM orders ORDER BY id DESC;"

.PHONY: pg-sales
pg-sales:
	docker compose exec postgres psql -U admin -d marketplace -c "SELECT * FROM order_sales;"

.PHONY: pg-reserves
pg-reserves:
	docker compose exec postgres psql -U admin -d marketplace -c "SELECT * FROM processed_orders;"

.PHONY: pg-all
pg-all: pg-items pg-orders pg-reserves pg-sales