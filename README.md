## Marketplace v2

Проект содержит два сервиса:

- Order Service — HTTP gateway `8080`, gRPC `50052`;
- Inventory Service — HTTP gateway `8081`, gRPC `50051`.

### Структура

- `cmd/order_app`, `cmd/inventory_app` — точки входа.
- `internal/bootstrap` — подключение зависимостей, запуск gRPC, HTTP и Swagger.
- `internal/api` — обработчики gRPC, `internal/services` — бизнес-логика.
- `internal/models` — заказ и товар, `internal/storage/pgstorage` — SQL и транзакции.
- `internal/clients/inventory_client` — вызов Inventory из Order.
- `internal/producer/order_producer` — отправка события в Kafka (топик из `kafka.order_created_topic`).
- `api` — контракты Protobuf, `internal/pb` — результат генерации.

### Запуск

Все сервисы и инфраструктура в Docker:

```bash
make up
```

Генерация gRPC-кода и Swagger:

```bash
make generate-api
```

Для локального запуска вместо `make up` запустите инфраструктуру, а затем каждый сервис в отдельном терминале:

```bash
docker compose up -d postgres kafka
make run-inventory
make run-order
```

Swagger UI:

- Inventory: `http://localhost:8081/docs/index.html`
- Order: `http://localhost:8080/docs/index.html`

Проверка гонок:

```bash
make race
```
