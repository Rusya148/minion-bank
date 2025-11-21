# Сервис decision

Назначение:
- Подписывается на `macroprudential.policy.selected`
- Принимает решение: `approve`/`decline`
- Сохраняет решение в PostgreSQL
- Публикует событие `decision.finalized` в Kafka

События:
- Топик входа: `macroprudential.policy.selected` (настраивается `TOPIC_POLICY_SELECTED`)
- Топик выхода: `decision.finalized` (настраивается `TOPIC_DECISION_FINALIZED`)
- Заголовки исходного события: `event_type=decision.finalized`, `version=1.0.0`, `event_id=<uuid>`
- Пейлоад исходящего события:
  ```json
  {
    "event_id": "uuid",
    "application_id": "uuid",
    "result": "approve",
    "reason": "policy A",
    "occurred_at": "2024-01-01T00:00:00Z",
    "schema_version": "1.0.0"
  }
  ```

База данных:
```
decisions(
  id uuid PRIMARY KEY,
  app_id uuid NOT NULL,
  result text NOT NULL,
  reason text NOT NULL,
  created_at timestamptz NOT NULL
)

processed_messages(
  message_id text PRIMARY KEY,
  processed_at timestamptz NOT NULL
)
```

Переменные окружения:
- `HTTP_PORT` — порт HTTP health/readiness (по умолчанию `8080`)
- `POSTGRES_DSN` — строка подключения к БД (по умолчанию `postgres://decision:d@localhost:5432/decision?sslmode=disable`)
- `KAFKA_BROKERS` — список брокеров, через запятую (по умолчанию `localhost:9092`)
- `KAFKA_CLIENT_ID` — client id (по умолчанию `decision`)
- `KAFKA_USERNAME`, `KAFKA_PASSWORD` — креды Kafka (опционально)
- `KAFKA_GROUP_ID` — consumer group id (по умолчанию `decision-consumer`)
- `TOPIC_POLICY_SELECTED` — входной топик (по умолчанию `macroprudential.policy.selected`)
- `TOPIC_DECISION_FINALIZED` — выходной топик (по умолчанию `decision.finalized`)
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
export POSTGRES_DSN="postgres://decision:d@localhost:5432/decision?sslmode=disable"
export KAFKA_BROKERS="localhost:9092"
go run ./cmd/decision
```

Docker:
```bash
docker build -t decision:local -f ./Dockerfile .
docker run --rm -p 8080:8080 \
  -e POSTGRES_DSN="postgres://decision:d@host.docker.internal:5432/decision?sslmode=disable" \
  -e KAFKA_BROKERS="host.docker.internal:9092" \
  decision:local
```

Развертывание:
- Helm чарт: `decision/charts/decision`
- Примеры значений: см. `infrastructure/values/decision.yaml`


