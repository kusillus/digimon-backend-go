# Digimon Backend

REST API built with Go using Hexagonal Architecture. Serves Digimon data from a PostgreSQL database.

## Tech Stack

- **Go 1.25+**
- **Fiber v2** — HTTP framework
- **PostgreSQL 16** — database
- **Docker + Docker Compose** — containerization
- **Air** — hot reload for development
- **Testcontainers** — integration tests with a real database

## Architecture

```
internal/
├── core/
│   ├── domain/       # Entities (Digimon, PaginatedResult)
│   ├── ports/        # Interfaces (DigimonRepository, DigimonService)
│   └── services/     # Business logic
└── adapters/
    ├── handlers/     # HTTP handlers (Fiber)
    └── repositories/ # PostgreSQL implementation
cmd/
├── api/              # Server entrypoint
└── seeder/           # Seeds data from digi-api.com
```

The dependency rule flows inward: `handlers → services → repositories`. The core never imports adapters.

## Prerequisites

- [Go 1.25+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) and Docker Compose v2

## Installation

```bash
git clone <repo-url>
cd digimon-backend
go mod download
```

## Running

### Development (hot reload)

```bash
docker compose up --build
```

Air watches for `.go` file changes and automatically recompiles and restarts the server. No manual restarts needed.

### Production

```bash
# Build and run with Docker
docker compose up --build

# Or build the binary directly
go build -o server ./cmd/api/main.go
DATABASE_URL=postgres://postgres:postgres@localhost:5432/digimons?sslmode=disable ./server
```

### Environment Variables

| Variable | Default | Description |
|---|---|---|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/digimons?sslmode=disable` | PostgreSQL connection string |

## Seeding Data

Fetches all Digimon from [digi-api.com](https://digi-api.com) and inserts them into the database.

```bash
# Requires the database to be running
docker compose up db -d
go run ./cmd/seeder/main.go
```

## API Reference

Base URL: `http://localhost:8080`

### GET /digimons

Returns a paginated list of Digimon.

**Query parameters:**

| Parameter | Type | Default | Allowed values |
|---|---|---|---|
| `page` | int | `0` | Any integer >= 0 |
| `limit` | int | `10` | `10`, `15`, `20`, `50` |

**Example:**

```bash
curl "http://localhost:8080/digimons?page=0&limit=20"
```

**Response:**

```json
{
  "data": [
    {
      "id": 1,
      "name": "Agumon",
      "releaseDate": "1997",
      "levels": [],
      "images": [],
      "types": [],
      "attributes": [],
      "descriptions": []
    }
  ],
  "page": 0,
  "limit": 20,
  "total": 1460,
  "totalPages": 73
}
```

---

### GET /digimons/:id

Returns a single Digimon by ID.

```bash
curl "http://localhost:8080/digimons/1"
```

**Responses:**
- `200` — Digimon found
- `400` — ID is not a valid integer
- `404` — Digimon not found

---

### GET /digimons/name/:name

Returns a single Digimon by name (case-sensitive).

```bash
curl "http://localhost:8080/digimons/name/Agumon"
```

**Responses:**
- `200` — Digimon found
- `404` — Digimon not found

## Testing

### Unit tests

Tests the HTTP handlers using mocks. No database required.

```bash
go test ./...
```

### Integration tests

Tests the PostgreSQL repository against a real database spun up via Docker (Testcontainers). Requires Docker running.

```bash
go test ./... -tags=integration -timeout 120s
```

### All tests

```bash
go test ./... -tags=integration -timeout 120s -v
```
