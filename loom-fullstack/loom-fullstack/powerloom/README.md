# PowerLoom API

Go + Gin backend with MySQL.

## Prerequisites

- Go 1.24+
- MySQL 8+

## Setup

1. Create database:
   ```sql
   CREATE DATABASE powerloom CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

2. Copy environment file:
   ```bash
   cp .env.example .env
   ```

3. Install dependencies and run:
   ```bash
   go mod tidy
   go run ./cmd/server
   ```

Migrations run automatically from `migrations/init.sql` on startup.

## API base path

All endpoints are under `/api/v1`.

- `POST /api/v1/login`
- `POST /api/v1/register` (public — username, password, role: worker|manager)
- `GET|POST|PUT|DELETE /api/v1/users` (manager)
- `GET|POST /api/v1/workers` (manager)
- `GET|POST|PUT /api/v1/looms` (manager)
- `POST /api/v1/looms/assign`, `DELETE /api/v1/looms/unassign` (manager)
- `POST /api/v1/worker/attendance` (worker)
- `POST /api/v1/worker/production` (authenticated)
- `GET /api/v1/worker/production/:worker_id/loom-price-split`
- `GET /api/v1/manager/loom/months`, etc. (manager)
- `POST /api/v1/manager/production/add` (manager)
- `GET /api/v1/manager/production/:worker_id/payment?loom_month_id=` (manager)
