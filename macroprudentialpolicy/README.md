# Сервис macroprudentialpolicy

Назначение:
- Подписывается на `leverage.calculated`
- Выбирает код политики на основе PDN (примерная логика)
- Сохраняет выбранную политику в PostgreSQL
- Публикует событие `macroprudential.policy.selected` в Kafka

События:
- Топик входа: `leverage.calculated` (настраивается `TOPIC_LEVERAGE_CALCULATED`)
- Топик выхода: `macroprudential.policy.selected` (настраивается `TOPIC_POLICY_SELECTED`)
- Заголовки исходного события: `event_type=macroprudential.policy.selected`, `version=1.0.0`, `event_id=<uuid>`
- Пейлоад исходящего события:
  ```json
  {
    "event_id": "uuid",
    "application_id": "uuid",
    "policy_code": "STD",
    "occurred_at": "2024-01-01T00:00:00Z",
    "schema_version": "1.0.0"
  }
  ```

База данных:
- Таблицы для хранения выбранной политики и обработанных сообщений — см. `migrations/`

Переменные окружения:
- `HTTP_PORT` — порт HTTP health/readiness (по умолчанию `8080`)
- `POSTGRES_DSN` — строка подключения к БД (по умолчанию `postgres://macro:m@localhost:5432/macro?sslmode=disable`)
- `KAFKA_BROKERS` — список брокеров, через запятую (по умолчанию `localhost:9092`)
- `KAFKA_CLIENT_ID` — client id (по умолчанию `macroprudentialpolicy`)
- `KAFKA_USERNAME`, `KAFKA_PASSWORD` — креды Kafka (опционально)
- `KAFKA_GROUP_ID` — consumer group id (по умолчанию `macro-consumer`)
- `TOPIC_LEVERAGE_CALCULATED` — входной топик (по умолчанию `leverage.calculated`)
- `TOPIC_POLICY_SELECTED` — выходной топик (по умолчанию `macroprudential.policy.selected`)
- `SHUTDOWN_TIMEOUT` — таймаут graceful shutdown (по умолчанию `10s`)

Health:
- `GET /healthz` → 200 ok, `GET /readyz` → 200 ready

Локальный запуск:
1) Поднять инфраструктуру:
```bash
cd infrastructure
HOST_IP=127.0.0.1 docker-compose up -d
```
2) Запустить сервис:
```bash
export POSTGRES_DSN="postgres://macro:m@localhost:5432/macro?sslmode=disable"
export KAFKA_BROKERS="localhost:9092"
go run ./cmd/macroprudentialpolicy
```

Docker:
```bash
docker build -t macroprudentialpolicy:local -f ./Dockerfile .
docker run --rm -p 8080:8080 \
  -e POSTGRES_DSN="postgres://macro:m@host.docker.internal:5432/macro?sslmode=disable" \
  -e KAFKA_BROKERS="host.docker.internal:9092" \
  macroprudentialpolicy:local
```

Развертывание:
- Helm чарт: `macroprudentialpolicy/charts/macroprudentialpolicy`
- Примеры значений: см. `infrastructure/values/macroprudentialpolicy.yaml`
