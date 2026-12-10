## Marketplace v2

Удалённая ветка настроена на `https://github.com/insukuro/marketplace_v2.git`.

Проект содержит два сервиса:

- Order Service — HTTP gateway `8080`, gRPC `50052`;
- Inventory Service — HTTP gateway `8081`, gRPC `50051`.

Запуск инфраструктуры:

```bash
make up
```

Генерация gRPC-кода и Swagger:

```bash
make generate-api
```

Запуск сервисов:

```bash
make run-inventory
make run-order
```

Проверка гонок:

```bash
make race
```