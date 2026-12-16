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
- `internal/consumer/order_consumer` — учёт продаж в Inventory по событиям Kafka.
- `api` — контракты Protobuf, `internal/pb` — результат генерации.

### Запуск

Все сервисы и инфраструктура в Docker:

```bash
make up
```

Если Docker не может скачать модули Go, в Linux/WSL выполните `make up-local`.
Нужны Go 1.25 с уже загруженными зависимостями и Docker той же архитектуры.
Команда собирает оба бинарника локально и запускает их в контейнерах.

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

### Как показать работу Kafka

1. После `make up` откройте Swagger Inventory. В `POST /inventory/items` создайте товар с новым ID: `{"itemId":"42","name":"Keyboard","quantity":10,"price":"3000"}`.
2. В Swagger Order выполните `POST /orders`: `{"userId":"1","itemId":"42","quantity":3}`.
3. В Inventory вызовите `GET /inventory/items/{itemId}/sales` с ID 42. После обработки события ожидается `{"orders":"1","quantity":"3","revenue":"9000"}`. Если запрос пришёл раньше события, повторите его через несколько секунд.
4. В Kafka UI (`http://localhost:8082`) проверьте топик `order.created` и группу `inventory-sales`. Логи: `docker compose logs -f inventory-service`.

Остаток уменьшается через gRPC, а не через Kafka. Consumer запускается вместе с Inventory и сохраняет продажи в `order_sales`. Повторная доставка того же `order_id` не увеличивает статистику. При ошибке БД consumer не подтверждает сообщение и переподключается. Некорректные события записывает в лог и пропускает.

Проверка гонок:

```bash
make race
```
