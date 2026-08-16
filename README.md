# Concertic Auth Service

REST API untuk autentikasi dan pengelolaan user menggunakan Go, Gin, PostgreSQL, dan JWT. Project ini menerapkan Clean Architecture agar setiap layer memiliki tanggung jawab yang jelas dan mudah dikembangkan.

## Features

- User registration
- User login
- JWT authentication
- User profile
- Password hashing dengan bcrypt
- Request validation
- Consistent API response
- PostgreSQL migration dengan Goose
- Structured logging
- Health dan readiness probe
- OpenAPI 3.1 specification
- Docker support

## Tech Stack

- Go
- Gin
- PostgreSQL
- pgx
- Goose
- JWT
- Zerolog
- Docker

## Project Structure

```text
.
├── cmd
│   └── app
├── config
├── docs
├── internal
│   ├── app
│   ├── controller
│   │   └── restapi
│   │       ├── middleware
│   │       └── v1
│   │           ├── request
│   │           └── response
│   ├── entity
│   ├── repo
│   │   └── persistent
│   └── usecase
├── migrations
├── pkg
│   ├── httpserver
│   ├── jwt
│   ├── logger
│   └── postgres
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── README.md
```

## Requirements

Pastikan tools berikut tersedia:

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

JWT_SECRET=change-this-secret-before-running-in-production
JWT_TOKEN_EXPIRY=24h

SWAGGER_ENABLED=true
```

Gunakan JWT secret yang aman dan berbeda untuk production.

## Running Locally

Jalankan PostgreSQL:

```powershell
make compose-up-db
```

Jalankan database migration:

```powershell
make migrate-up
```

Jalankan aplikasi:

```powershell
make run
```

Aplikasi tersedia di:

```text
http://localhost:8080
```

## Running with Docker

Build dan jalankan database, migration, dan aplikasi:

```powershell
make compose-up
```

Melihat status container:

```powershell
make compose-ps
```

Melihat log:

```powershell
make compose-logs
```

Menghentikan seluruh container:

```powershell
make compose-down
```

## API Endpoints

| Method | Endpoint            | Authentication | Description                              |
| ------ | ------------------- | -------------- | ---------------------------------------- |
| GET    | `/healthz`          | No             | Memeriksa apakah aplikasi berjalan       |
| GET    | `/readyz`           | No             | Memeriksa kesiapan aplikasi dan database |
| POST   | `/v1/auth/register` | No             | Registrasi user                          |
| POST   | `/v1/auth/login`    | No             | Login dan mendapatkan access token       |
| GET    | `/v1/user/profile`  | Bearer Token   | Mendapatkan profile user                 |
| GET    | `/openapi.json`     | No             | OpenAPI specification dalam format JSON  |
| GET    | `/openapi.yaml`     | No             | OpenAPI specification dalam format YAML  |

## API Usage

### Register

```powershell
curl.exe -i -X POST http://localhost:8080/v1/auth/register -H "Content-Type: application/json" -d '{"username":"rojak","email":"rojak@example.com","password":"password123"}'
```

Response:

```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "rojak",
    "email": "rojak@example.com",
    "created_at": "2026-08-16T10:12:59Z",
    "updated_at": "2026-08-16T10:12:59Z"
  }
}
```

### Login

```powershell
curl.exe -i -X POST http://localhost:8080/v1/auth/login -H "Content-Type: application/json" -d '{"email":"rojak@example.com","password":"password123"}'
```

Response:

```json
{
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 86400
  }
}
```

### Profile

Login dan simpan access token:

```powershell
$login = Invoke-RestMethod -Method POST -Uri "http://localhost:8080/v1/auth/login" -ContentType "application/json" -Body '{"email":"rojak@example.com","password":"password123"}'
```

```powershell
$token = $login.data.access_token
```

Akses profile:

```powershell
curl.exe -i http://localhost:8080/v1/user/profile -H "Authorization: Bearer $token"
```

Response:

```json
{
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "rojak",
    "email": "rojak@example.com",
    "created_at": "2026-08-16T10:12:59Z",
    "updated_at": "2026-08-16T10:12:59Z"
  }
}
```

## API Response

Single resource menggunakan object `data`:

```json
{
  "data": {}
}
```

Collection menggunakan array `data` dan dapat memiliki pagination metadata:

```json
{
  "data": [],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 0
  }
}
```

Error menggunakan object `error`:

```json
{
  "error": {
    "code": "INVALID_CREDENTIALS",
    "message": "invalid credentials"
  }
}
```

Validation error dapat memiliki `details`:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "request validation failed",
    "details": [
      {
        "field": "email",
        "message": "email must be a valid email address"
      }
    ]
  }
}
```

## Database Migration

Membuat migration baru:

```powershell
make migrate-create name=create_table_name
```

Menjalankan pending migration:

```powershell
make migrate-up
```

Rollback migration terakhir:

```powershell
make migrate-down
```

Melihat status migration:

```powershell
make migrate-status
```

## OpenAPI

Generate ulang OpenAPI specification:

```powershell
make openapi
```

File hasil generate tersedia di:

```text
docs/swagger.json
docs/swagger.yaml
```

Jika konfigurasi berikut diaktifkan:

```env
SWAGGER_ENABLED=true
```

Specification dapat diakses melalui:

```text
http://localhost:8080/openapi.json
http://localhost:8080/openapi.yaml
```

Jika `SWAGGER_ENABLED=false`, kedua endpoint tersebut tidak didaftarkan.
