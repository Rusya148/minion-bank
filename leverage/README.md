# Сервис leverage

Назначение:
- Подписывается на `applications.created`
- Считает ПДН: `(expenses / income) * 100` (если `income == 0`, ПДН = `100`)
- Сохраняет результат в PostgreSQL
- Публикует событие `leverage.calculated` в Kafka

Таблицы:
```
leverages(
  id uuid PRIMARY KEY,
  app_id uuid NOT NULL,
  income bigint NOT NULL,
  expenses bigint NOT NULL,
  pdn_percent double precision NOT NULL,
  created_at timestamptz NOT NULL
)

processed_messages(
  message_id text PRIMARY KEY,
  processed_at timestamptz NOT NULL
)
```

События:
- Топик входа: `applications.created` (настраивается `TOPIC_APPLICATIONS_CREATED`)
- Топик выхода: `leverage.calculated` (настраивается `TOPIC_LEVERAGE_CALCULATED`)
- Заголовки исходного события: `event_type=leverage.calculated`, `version=1.0.0`, `event_id=<uuid>`
- Пейлоад исходящего события:
  ```json
  {
    "event_id": "uuid",
    "application_id": "uuid",
    "pdn": 37.5,
    "occurred_at": "2024-01-01T00:00:00Z",
    "schema_version": "1.0.0"
  }
  ```

Переменные окружения:
- `HTTP_PORT` — порт HTTP health/readiness (по умолчанию `8080`)
- `POSTGRES_DSN` — строка подключения к БД (по умолчанию `postgres://leverage:leverage@localhost:5432/leverage?sslmode=disable`)
- `KAFKA_BROKERS` — список брокеров, через запятую (по умолчанию `localhost:9092`)
- `KAFKA_CLIENT_ID` — client id (по умолчанию `leverage`)
- `KAFKA_USERNAME`, `KAFKA_PASSWORD` — креды Kafka (опционально)
- `KAFKA_GROUP_ID` — consumer group id (по умолчанию `leverage-consumer`)
- `TOPIC_APPLICATIONS_CREATED` — входной топик (по умолчанию `applications.created`)
- `TOPIC_LEVERAGE_CALCULATED` — выходной топик (по умолчанию `leverage.calculated`)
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
export POSTGRES_DSN="postgres://leverage:leverage@localhost:5432/leverage?sslmode=disable"
export KAFKA_BROKERS="localhost:9092"
go run ./cmd/leverage
```

Docker:
```bash
docker build -t leverage:local -f ./Dockerfile .
docker run --rm -p 8080:8080 \
  -e POSTGRES_DSN="postgres://leverage:leverage@host.docker.internal:5432/leverage?sslmode=disable" \
  -e KAFKA_BROKERS="host.docker.internal:9092" \
  leverage:local
```

Развертывание:
- Helm чарт: `leverage/charts/leverage`
- Примеры значений: см. `infrastructure/values/leverage.yaml`

