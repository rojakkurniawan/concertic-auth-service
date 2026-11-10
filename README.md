# Concertic Auth Service

REST API untuk autentikasi dan pengelolaan user Concertic menggunakan Go, Gin, PostgreSQL, Redis, dan JWT.

## Features

- Registrasi, login, dan profil user
- JWT access dan refresh token, dengan rotasi refresh token
- Blacklist token di Redis dan otorisasi berbasis role
- Health probe, Prometheus metrics, dan dokumentasi OpenAPI

## Tech Stack

Go, Gin, PostgreSQL, Redis, pgx, JWT, Goose, Zerolog, Prometheus, Docker.

## Requirements

- Go
- Docker dan Docker Compose
- GNU Make

## Environment Configuration

```powershell
Copy-Item .env.example .env
```

Isi environment mengikuti `.env.example`.
Ganti `JWT_SECRET` dengan string acak minimal 32 karakter.

## Running with Docker

```powershell
make compose-up
make compose-ps
make compose-logs
make compose-down
```

Aplikasi tersedia di [http://localhost:8080](http://localhost:8080).

## Running Locally

```powershell
make compose-up-deps
make migrate-up
make run
```

## Development Commands

```powershell
make format
make deps
make build
make openapi
```

## API Endpoints

Publik:

| Method | Path | Keterangan |
| --- | --- | --- |
| POST | `/v1/auth/register` | Mendaftarkan user baru |
| POST | `/v1/auth/login` | Login dan menerbitkan access serta refresh token |
| POST | `/v1/auth/refresh` | Menukar refresh token dengan pasangan token baru |
| GET | `/v1/auth/organizers/:userID` | Profil publik organizer |

Memerlukan `Authorization: Bearer <access_token>`:

| Method | Path | Keterangan |
| --- | --- | --- |
| POST | `/v1/auth/logout` | Mencabut sesi dan memasukkan token ke blacklist |
| GET | `/v1/auth/user` | Profil user yang sedang login |
| PATCH | `/v1/auth/user` | Mengubah profil user |
| PATCH | `/v1/auth/user/password` | Mengubah password |

Role `organizer`:

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/v1/auth/user/organizer` | Profil organizer milik user yang login |
| PATCH | `/v1/auth/user/organizer` | Mengubah profil organizer milik sendiri |

Role `admin`:

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/v1/auth/admin/users` | Daftar user |
| GET | `/v1/auth/admin/users/:userID` | Detail satu user |
| PATCH | `/v1/auth/admin/users/:userID/role` | Mengubah role user |
| GET | `/v1/auth/admin/users/:userID/organizer` | Profil organizer milik user tersebut |
| PATCH | `/v1/auth/admin/users/:userID/organizer` | Mengubah profil organizer milik user tersebut |

## Health Check

| Method | Path       | Keterangan                           |
| ------ | ---------- | ------------------------------------ |
| GET    | `/healthz` | Proses aplikasi hidup                |
| GET    | `/readyz`  | PostgreSQL dan Redis dapat dihubungi |
| GET    | `/metrics` | Metrik Prometheus, jika `METRICS_ENABLED=true` |
| GET    | `/openapi.json` | Spesifikasi OpenAPI, jika `SWAGGER_ENABLED=true` |
