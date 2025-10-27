# myapp (Go + Hexagonal + DDD + Prisma + PostgreSQL)

This repository is a minimal Hexagonal (Ports & Adapters) + DDD skeleton written in Go.
It uses PostgreSQL with Prisma Client Go as the data adapter.
The database URL is intentionally left as a placeholder `[url]` in `.env` to keep the app portable.

## Architecture

- `internal/domain`: Domain entities and invariants
- `internal/application`: Use case services (application layer)
- `internal/ports`: Interfaces that define inbound/outbound ports
- `internal/adapters`: Adapters for external systems (HTTP, DB, etc.)
- `cmd/myapp`: Application entry point

## Directory Tree

```
myapp/
├─ cmd/myapp/main.go
├─ go.mod
├─ .env
├─ internal/
│  ├─ domain/
│  │   └─ claim.go
│  ├─ application/
│  │   └─ claim_service.go
│  ├─ ports/
│  │   ├─ claim_repository.go
│  │   └─ http_handler.go
│  ├─ adapters/
│  │   ├─ db/
│  │   │   ├─ prisma/
│  │   │   │   └─ schema.prisma
│  │   │   └─ repo_prisma.go
│  │   └─ httpadapter/
│  │       └─ server.go
│  └─ config/
│      └─ config.go
```

## Prerequisites

- Go 1.22+
- Node.js (for Prisma CLI)
- PostgreSQL
- Prisma Client Go (`github.com/steebchen/prisma-client-go`)

## Setup

1) Install dependencies
```bash
go mod tidy
npm i -g prisma
```

2) Configure database URL
- Edit `.env` and replace `DATABASE_URL=[url]` with a real PostgreSQL connection string.
  Example:
  `postgresql://user:password@host:5432/dbname?schema=public`
  If your password contains special characters, URL-encode them.

3) Generate Prisma client and apply migrations
```bash
cd internal/adapters/db/prisma
prisma generate
# Optionally create and apply a dev migration:
prisma migrate dev --name init
cd -
```

> Note: Prisma Client Go code is generated under `internal/adapters/db/prisma/client`.
> The repository adapter imports that generated package path. If the path differs, update the import accordingly.

4) Run the server
```bash
go run ./cmd/myapp
```

The server listens on `:8080` and exposes:
- `GET  /claims/:id`
- `POST /claims`
- `POST /claims/:id/approve`

## Design Notes

- The domain layer holds business logic and invariants.
- The application layer coordinates use cases, depending only on ports.
- The DB adapter implements `ClaimRepository` using Prisma.
- The HTTP adapter uses Fiber to expose endpoints.
- Prisma schema lives in `internal/adapters/db/prisma/schema.prisma`.

## TODOs

- Replace `[url]` in `.env` with your actual connection string.
- Confirm `prisma-client-go` version compatibility with your Prisma CLI.
- Add end-to-end and integration tests with a dedicated test database or schema.
- Consider splitting read/write models (CQRS) for complex domains.
- Add logging, metrics, graceful shutdown, health checks, and OpenAPI docs.
