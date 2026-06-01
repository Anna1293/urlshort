# URL Shortener (Go)

Учебный backend-проект: укоротитель ссылок с **REST API**, **PostgreSQL**, **Redis** (кэш) и **Docker Compose**.

## Возможности

- `POST /api/v1/links` — создать короткую ссылку
- `GET /api/v1/links/{code}` — информация о ссылке
- `GET /{code}` — редирект на оригинальный URL
- `GET /health` — проверка живости сервиса
- Кэш популярных ссылок в **Redis** (TTL 24 ч)
- Счётчик переходов в **PostgreSQL**

## Стек

Go 1.22 · chi · pgx · go-redis · PostgreSQL 16 · Redis 7 · Docker

## Быстрый старт (Docker)

```bash
cd urlshort
docker compose up --build -d
```

Сервис: http://localhost:8080

## Примеры curl

### Health

```bash
curl -s http://localhost:8080/health
```

### Создать короткую ссылку

```bash
curl -s -X POST http://localhost:8080/api/v1/links \
  -H "Content-Type: application/json" \
  -d "{\"url\":\"https://go.dev/doc/\"}"
```

Пример ответа:

```json
{
  "code": "a1B2c3D",
  "original_url": "https://go.dev/doc/",
  "short_url": "http://localhost:8080/a1B2c3D",
  "clicks": 0,
  "created_at": "2026-05-29T12:00:00Z"
}
```

### Получить информацию

```bash
curl -s http://localhost:8080/api/v1/links/a1B2c3D
```

### Редирект (в браузере или с -L)

```bash
curl -s -o /dev/null -w "%{http_code} %{redirect_url}\n" -L http://localhost:8080/a1B2c3D
```

## Локальный запуск без Docker (API)

```bash
# PostgreSQL на :5433, Redis на :6380 (см. docker-compose — только БД)
docker compose up -d postgres redis

cp .env.example .env
go mod tidy
go run ./cmd/server
```

## Структура

```
cmd/server/          — точка входа
internal/
  config/            — конфигурация из env
  handler/           — HTTP handlers
  service/           — бизнес-логика
  repository/        — Postgres + Redis
  codec/             — генерация короткого кода
migrations/          — SQL-схема
```

## Переменные окружения

| Переменная     | По умолчанию                                      |
|----------------|---------------------------------------------------|
| `HTTP_ADDR`    | `:8080`                                           |
| `BASE_URL`     | `http://localhost:8080`                           |
| `DATABASE_URL` | `postgres://urlshort:urlshort@localhost:5432/...` |
| `REDIS_ADDR`   | `localhost:6379`                                  |

## Тесты

```bash
go test ./...
```

## Лицензия

MIT
