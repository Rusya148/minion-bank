# Сервис application

Назначение:
- Принимает заявки через HTTP: `POST /api/v1/applications`
- Сохраняет заявку в PostgreSQL
- Публикует событие `applications.created` в Kafka

API:
- `POST /api/v1/applications`
  - Тело запроса:
    ```json
    {
      "applicant_id": "user-123",
      "income": 120000,
      "expenses": 45000,
      "amount_requested": 300000
    }
    ```
  - Ответ:
    ```json
    { "id": "uuid" }
    ```
- Health: `GET /healthz` → 200 ok, Readiness: `GET /readyz` → 200 ready

События:
- Топик продьюсинга: `applications.created` (настраивается `TOPIC_APPLICATIONS_CREATED`)
- Заголовки: `event_type=applications.created`, `version=1.0.0`, `event_id=<uuid>`
- Пейлоад:
  ```json
  {
    "event_id": "uuid",
    "application_id": "uuid",
    "applicant_id": "string",
    "income": 120000,
    "expenses": 45000,
    "amount_requested": 300000,
    "occurred_at": "2024-01-01T00:00:00Z",
    "schema_version": "1.0.0"
  }
  ```

База данных:
```
applications(
  id uuid PRIMARY KEY,
  income bigint NOT NULL,
  expenses bigint NOT NULL,
  created_at timestamptz NOT NULL
)
```

Переменные окружения:
- `HTTP_PORT` — порт HTTP сервера (по умолчанию `8080`)
- `POSTGRES_DSN` — строка подключения к БД (по умолчанию `postgres://app:app@localhost:5432/application?sslmode=disable`)
- `KAFKA_BROKERS` — список брокеров, через запятую (по умолчанию `localhost:9092`)
- `KAFKA_CLIENT_ID` — client id продьюсера (по умолчанию `application`)
- `KAFKA_USERNAME`, `KAFKA_PASSWORD` — креды Kafka (опционально)
- `TOPIC_APPLICATIONS_CREATED` — топик выхода (по умолчанию `applications.created`)
- `SHUTDOWN_TIMEOUT` — таймаут graceful shutdown (например, `10s`)

Локальный запуск:
1) Поднять инфраструктуру (Kafka, Postgres):
```bash
cd infrastructure
HOST_IP=127.0.0.1 docker-compose up -d
```
2) Запустить сервис:
```bash
export POSTGRES_DSN="postgres://app:app@localhost:5432/application?sslmode=disable"
export KAFKA_BROKERS="localhost:9092"
go run ./cmd/application
```

Docker:
```bash
docker build -t application:local -f ./Dockerfile .
docker run --rm -p 8080:8080 \
  -e POSTGRES_DSN="postgres://app:app@host.docker.internal:5432/application?sslmode=disable" \
  -e KAFKA_BROKERS="host.docker.internal:9092" \
  application:local
```

Развертывание:
- Helm чарт: `application/charts/application`
- Примеры значений: см. `infrastructure/values/application.yaml`
