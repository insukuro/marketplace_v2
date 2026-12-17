# Marketplace v2

Два сервиса на Go для оформления заказов и учёта товаров. Order принимает заказы. Inventory хранит цены и остатки, резервирует товар и считает продажи.

## Запуск

Запустите Docker Desktop или Docker Engine с Compose. Затем запустите проект из корневого каталога.

```sh
docker compose up --build --wait
```

| Сервис | Интерфейс | Спецификация | gRPC |
| --- | --- | --- | --- |
| Inventory | [Swagger UI](http://localhost:8081/docs/index.html) | [swagger.json](http://localhost:8081/swagger.json) | `localhost:50051` |
| Order | [Swagger UI](http://localhost:8080/docs/index.html) | [swagger.json](http://localhost:8080/swagger.json) | `localhost:50052` |

У каждого сервиса свой Swagger. Адреса [localhost:8081](http://localhost:8081/) и [localhost:8080](http://localhost:8080/) открывают документацию соответствующего сервиса. Внешние JSON-вызовы доступны только через Swagger/gRPC-Gateway; собственных REST-маршрутов приложение не содержит.

При старте Compose создаёт топик `order.created` через одноразовый контейнер `kafka-init`. Его статус `Exited (0)` означает, что топик готов. В [Kafka UI](http://localhost:8082/) можно посмотреть сообщения и состояние группы `inventory-sales`.

## Архитектура

```mermaid
flowchart LR
    Client[Клиент] -->|Swagger/gRPC-Gateway 8080| Order[Order]
    Client -->|Swagger/gRPC-Gateway 8081| Inventory[Inventory]
    Order -->|gRPC CheckStock| Inventory
    Order -->|orders| DB[(PostgreSQL)]
    Inventory -->|items, processed_orders, order_sales| DB
    Order -->|order.created| Kafka[Kafka]
    Kafka -->|inventory-sales| Inventory
```

JSON-вызовы проходят только через gRPC-Gateway, сгенерированный из protobuf-контрактов и Swagger-аннотаций; внутренняя логика вызывается через gRPC. У сервисов общая база PostgreSQL `marketplace`. Каждый сервис при запуске создаёт свои таблицы.

1. Order записывает заказ со статусом `pending` и передаёт в Inventory номер заказа, товар и количество.
2. Inventory в одной транзакции блокирует строку товара, записывает резерв в `processed_orders` и уменьшает остаток в `items`. Повтор того же запроса возвращает цену первого резерва. Изменение товара или количества для уже занятого номера даёт ответ 409 через gRPC-Gateway.
3. Order умножает цену на количество, сохраняет итоговую сумму и статус `confirmed`, затем публикует событие `order.created` в Kafka.
4. Inventory записывает продажу в `order_sales` и подтверждает обработку сообщения. Уникальный `order_id` защищает статистику от повторной доставки.

Резервирование, подтверждение заказа и публикация в Kafka выполняются отдельно. При ошибке резерва заказ остаётся в `pending`. Если публикация не удалась после подтверждения, заказ уже сохранён, а продажа может отсутствовать в статистике.

## Проверка заказа через Swagger

Откройте обе страницы Swagger. Для каждого запроса нажмите **Try it out**, затем **Execute**. Пример рассчитан на товар без предыдущих продаж.

1. В Inventory выполните `POST /inventory/items` с телом `{"itemId":"42","name":"Клавиатура","quantity":10,"price":"3000"}`. Для существующего товара запрос заменит цену и остаток.
2. В Order выполните `POST /orders` с телом `{"userId":"1","itemId":"42","quantity":3}`. В ответе будут `orderId`, статус `confirmed` и сумма `9000`.
3. Подставьте полученный номер в `GET /orders/{orderId}`. Проверьте остаток через `GET /inventory/items/{itemId}` для товара `42`. Должно остаться 7 штук.
4. Вызовите `GET /inventory/items/{itemId}/sales`. После обработки события ответ будет `{"orders":"1","quantity":"3","revenue":"9000"}`. Если статистика ещё не обновилась, повторите запрос через несколько секунд.

Для проверки наличия используйте `POST /inventory/check` с телом `{"itemId":"42","quantity":3}`. Без `orderId` остаток сохраняется. С положительным `orderId` запрос резервирует товар. При оформлении заказа этот вызов делает сам Order.

## Структура проекта

| Каталог | Назначение |
| --- | --- |
| `cmd/order_app`, `cmd/inventory_app` | Точки входа |
| `config`, `internal/bootstrap` | Настройки, подключение зависимостей, запуск Swagger/gRPC-Gateway и gRPC |
| `api`, `internal/pb` | Контракты Protobuf, сгенерированный Go-код и спецификации Swagger |
| `internal/api` | Обработчики методов gRPC |
| `internal/services`, `internal/models` | Операции с заказами и товарами, модели и проверки данных |
| `internal/storage/pgstorage` | SQL и транзакции PostgreSQL |
| `internal/clients` | gRPC-клиент Inventory |
| `internal/producer`, `internal/consumer` | Публикация и обработка событий Kafka |

## Разработка

```sh
docker compose up --wait postgres kafka kafka-init kafka-ui
go run ./cmd/inventory_app
go run ./cmd/order_app
```

Локальные настройки хранятся в [config.yaml](config.yaml), контейнерные в [config.docker.yaml](config.docker.yaml). Путь к файлу можно указать в `configPath`. PostgreSQL доступен с хоста на порту `55432`, Kafka на `9092`.
В контейнерах используются `postgres:5432` и `kafka:9094`.

```sh
go test ./...
go vet ./...
```
