# go-crud

REST API for a blog platform with Users, Posts, and Comments domains. Built with Go, PostgreSQL, and a layered architecture using interface-driven dependency injection.

## Tech Stack

- **Go 1.22+** with `net/http` standard library routing
- **PostgreSQL** via `jackc/pgx/v5` (raw SQL, no ORM)
- **JWT** authentication via `golang-jwt/jwt/v5`
- **Structured logging** via `log/slog` (JSON output)
- **Docker Compose** for local database
- **testify** for assertions and mock generation

## Project Structure

```
go-crud/
├── Dockerfile                   # Multi-stage build
├── docker-compose.yml
├── Makefile
├── .golangci.yml
└── internal/
    ├── cmd/api/main.go          # Entry point, DI wiring, routing
    ├── config/config.go         # Environment configuration
    ├── database/
    │   ├── database.go          # pgxpool connection
    │   ├── migrate.go           # Auto-migrations with go:embed
    │   └── migrations/
    │       ├── 001_init.sql     #   Users, posts, comments schema
    │       └── 002_add_refresh_tokens.sql
    ├── auth/                    # Authentication domain
    │   ├── model.go             #   Token pair, login/refresh requests
    │   ├── jwt.go               #   JWT token generation and validation
    │   ├── service.go           #   Register, login, refresh logic
    │   ├── handler.go           #   Auth endpoints + RequireAuth middleware
    │   └── repository.go        #   Refresh token persistence
    ├── user/                    # User domain
    │   ├── model.go             #   Types, DTOs, sentinel errors
    │   ├── repository.go        #   Interface + pgx implementation
    │   ├── repository_test.go   #   Integration tests (testcontainers)
    │   ├── service.go           #   Business logic with validation
    │   ├── handler.go           #   HTTP handlers
    │   ├── handler_test.go      #   Unit tests (mocked service)
    │   └── service_test.go      #   Unit tests (mocked repo)
    ├── post/                    # Post domain (same layout)
    ├── comment/                 # Comment domain (same layout)
    ├── middleware/               # HTTP middleware
    │   └── middleware.go        #   Recovery, RequestID, Logger, CORS
    ├── response/                # Shared JSON response helpers
    │   └── response.go
    ├── health/                  # Health check endpoint
    │   └── handler.go
    ├── logger/                  # Structured logging setup
    │   └── logger.go
    ├── pagination/              # Pagination parsing and response
    │   └── pagination.go
    └── testutil/                # Shared test helpers
        └── testutil.go
```

Every domain follows the same layered pattern:

```
Handler -> Service interface -> Repository interface -> PostgreSQL
```

Constructor injection wires dependencies in `main.go`:

```
pool -> NewRepository(pool) -> NewService(repo, ...) -> NewHandler(svc)
```

## Quick Start

### 1. Start PostgreSQL

```bash
docker compose up -d
```

### 2. Run the server (migrations run automatically)

```bash
go run ./internal/cmd/api/
```

The server starts on `http://localhost:8080`.

### 3. Makefile targets

```bash
make build       # Build binary
make test        # Run all tests
make lint        # Run golangci-lint
make migrate     # Apply migrations
make docker-up   # Start PostgreSQL
make docker-down # Stop PostgreSQL
```

### 4. Run tests

```bash
# All tests (repository tests require Docker for testcontainers)
go test ./... -v

# Handler unit tests only (no database needed)
go test ./internal/user/ -run TestHandler -v

# Repository integration tests only
go test ./internal/user/ -run TestRepository -v
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/go_crud?sslmode=disable` | PostgreSQL connection string |
| `JWT_SECRET` | `change-me-in-production` | Secret key for JWT signing |
| `JWT_ACCESS_EXPIRY` | `15m` | Access token lifetime |
| `JWT_REFRESH_EXPIRY` | `168h` | Refresh token lifetime (7 days) |
| `MIGRATE_ON_START` | `true` | Run migrations automatically on startup |
| `LOG_LEVEL` | `info` | Log level (`debug`, `info`, `warn`, `error`) |

## API Endpoints

### Authentication

| Method | Path | Body | Description |
|--------|------|------|-------------|
| `POST` | `/api/auth/register` | `{"name", "email", "password"}` | Register new user |
| `POST` | `/api/auth/login` | `{"email", "password"}` | Login and get tokens |
| `POST` | `/api/auth/refresh` | `{"refresh_token"}` | Refresh access token |

### Users

| Method | Path | Body | Description |
|--------|------|------|-------------|
| `POST` | `/api/users` | `{"name", "email", "password"}` | Create user |
| `GET` | `/api/users?page=1&limit=20` | - | List users (paginated) |
| `GET` | `/api/users/{id}` | - | Get user by ID |
| `PUT` | `/api/users/{id}` | `{"name"?, "email"?}` | Update user |
| `DELETE` | `/api/users/{id}` | - | Delete user |

### Posts

| Method | Path | Body | Description |
|--------|------|------|-------------|
| `POST` | `/api/posts` | `{"user_id", "title", "content"}` | Create post |
| `GET` | `/api/posts?page=1&limit=20` | - | List all posts (paginated) |
| `GET` | `/api/posts?user_id={id}&page=1&limit=20` | - | List posts by user (paginated) |
| `GET` | `/api/posts/{id}` | - | Get post by ID |
| `PUT` | `/api/posts/{id}` | `{"title"?, "content"?}` | Update post |
| `DELETE` | `/api/posts/{id}` | - | Delete post |

### Comments

| Method | Path | Body | Description |
|--------|------|------|-------------|
| `POST` | `/api/comments` | `{"post_id", "user_id", "body"}` | Create comment |
| `GET` | `/api/comments?post_id={id}&page=1&limit=20` | - | List comments by post (paginated) |
| `GET` | `/api/comments/{id}` | - | Get comment by ID |
| `PUT` | `/api/comments/{id}` | `{"body"?}` | Update comment |
| `DELETE` | `/api/comments/{id}` | - | Delete comment |

### Pagination

All list endpoints return paginated responses:

```json
{
  "data": [...],
  "page": 1,
  "limit": 20,
  "total": 150,
  "total_pages": 8
}
```

Query parameters: `page` (default 1), `limit` (default 20, max 100).

## Example Usage

```bash
# Register a user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"secret123"}'

# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret123"}'

# Create a post (with auth token)
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{"user_id":"<user-uuid>","title":"Hello World","content":"My first post"}'

# List posts with pagination
curl "http://localhost:8080/api/posts?page=1&limit=10"

# List posts by user
curl "http://localhost:8080/api/posts?user_id=<user-uuid>&page=1&limit=10"

# Refresh access token
curl -X POST http://localhost:8080/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<refresh_token>"}'
```

## Error Responses

All errors return JSON:

```json
{"error": "user not found"}
```

Validation errors include field-level details:

```json
{
  "errors": {
    "Email": "required",
    "Password": "min"
  }
}
```

| Status | Meaning |
|--------|---------|
| `400` | Invalid request body |
| `401` | Unauthorized (missing or invalid token) |
| `404` | Resource not found |
| `409` | Conflict (e.g. duplicate email) |
| `422` | Validation error |
| `500` | Internal server error |

## Database Schema

UUID primary keys with `gen_random_uuid()`, `TIMESTAMPTZ` timestamps, and cascade deletes:

```sql
users:          id, name, email (unique), password, created_at, updated_at
posts:          id, user_id (FK -> users), title, content, created_at, updated_at
comments:       id, post_id (FK -> posts), user_id (FK -> users), body, created_at, updated_at
refresh_tokens: id, user_id (FK -> users), token (unique), expires_at
```

Indexes on all foreign key columns for query performance.

## Structured Logging

All requests are logged as JSON via `log/slog`:

```json
{
  "time": "2026-08-18T12:00:00Z",
  "level": "INFO",
  "msg": "request",
  "method": "GET",
  "path": "/api/posts",
  "status": 200,
  "duration": "1.2ms",
  "request_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
}
```

## Middleware Chain

Applied in order: Recovery -> RequestID -> Logger -> CORS

- **Recovery**: Catches panics and returns 500
- **RequestID**: Reads `X-Request-ID` header or generates UUID
- **Logger**: Logs each request with method, path, status, duration
- **CORS**: Sets permissive CORS headers for development
