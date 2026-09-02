# Concertic Auth Service

REST API untuk autentikasi dan pengelolaan user Concertic menggunakan Go, Gin, PostgreSQL, Redis, dan JWT.

## Features

- User registration dan login
- JWT access dan refresh token
- Refresh token rotation
- Redis token blacklist
- Role-based authorization
- User profile
- Password hashing dengan bcrypt
- Request validation
- Health dan readiness probe
- Prometheus metrics
- OpenAPI documentation
- Docker support

## Tech Stack

- Go
- Gin
- PostgreSQL
- Redis
- pgx
- JWT
- Goose
- Zerolog
- Prometheus
- Docker

## Requirements

Pastikan tools berikut sudah tersedia:

- Go
- Docker dan Docker Compose
- GNU Make

## Environment Configuration

Salin `.env.example` menjadi `.env`:

```powershell
Copy-Item .env.example .env
```

Konfigurasi utama:

```env
APP_NAME=concertic-auth-service
APP_VERSION=1.0.0

GIN_MODE=debug
HTTP_PORT=8080

LOG_LEVEL=debug

PG_URL=postgres://concertic:concertic@localhost:5432/concertic_auth?sslmode=disable
PG_POOL_MAX=5
PG_TIMEZONE=UTC

REDIS_URL=redis://localhost:6379/0
REDIS_POOL_MAX=10

JWT_SECRET=replace-with-random-secret-at-least-32-characters
JWT_ACCESS_TOKEN_EXPIRY=15m
JWT_REFRESH_TOKEN_EXPIRY=168h

METRICS_ENABLED=true
SWAGGER_ENABLED=true

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://concertic:concertic@localhost:5432/concertic_auth?sslmode=disable
GOOSE_MIGRATION_DIR=./migrations
GOOSE_TABLE=goose_db_version
```

Gunakan `JWT_SECRET` acak dengan panjang minimal 32 karakter. Jangan commit file `.env`.

## Running with Docker

Jalankan seluruh service:

```powershell
make compose-up
```

Lihat status container:

```powershell
make compose-ps
```

Lihat log:

```powershell
make compose-logs
```

Hentikan seluruh service:

```powershell
make compose-down
```

Aplikasi tersedia di:

```text
http://localhost:8080
```

## Running Locally

Jalankan PostgreSQL dan Redis:

```powershell
make compose-up-deps
```

Jalankan migration:

```powershell
make migrate-up
```

Jalankan aplikasi:

```powershell
make run
```

## Development Commands

Format source code:

```powershell
make format
```

Rapikan dependencies:

```powershell
make deps
```

Build aplikasi:

```powershell
make build
```

Generate OpenAPI:

```powershell
make openapi
```

## Health Check

```text
GET /healthz
GET /readyz
```

`/healthz` memeriksa status aplikasi, sedangkan `/readyz` memeriksa koneksi PostgreSQL dan Redis.