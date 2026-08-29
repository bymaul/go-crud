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
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── .golangci.yml
└── internal/
    ├── cmd/api/
    │   └── main.go              # Entry point, DI wiring, versioned routing
    ├── config/config.go         # Environment configuration
    ├── database/
    │   ├── database.go          # pgxpool connection
    │   ├── migrate.go           # Auto-migrations with go:embed
    │   └── migrations/
    │       ├── 001_init.sql     #   Users, posts, comments schema
    │       ├── 002_add_refresh_tokens.sql
    │       └── 003_add_role_to_users.sql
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
    │   ├── middleware.go        #   Recovery, RequestID, Logger, CORS
    │   ├── rbac.go              #   RequireRole, context helpers
    │   └── rbac_test.go         #   Unit tests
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
go run ./internal/cmd/api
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

All endpoints are versioned under `/api/v1/`.

### Authentication (Public)

| Method | Path | Body | Description |
|--------|------|------|-------------|
| `POST` | `/api/v1/auth/register` | `{"name", "email", "password"}` | Register new user (default role: `user`) |
| `POST` | `/api/v1/auth/login` | `{"email", "password"}` | Login and get tokens |
| `POST` | `/api/v1/auth/refresh` | `{"refresh_token"}` | Refresh access token |

### Users (Authenticated)

| Method | Path | Body | Roles | Description |
|--------|------|------|-------|-------------|
| `GET` | `/api/v1/users?page=1&limit=20` | - | any | List users (paginated) |
| `GET` | `/api/v1/users/{id}` | - | any | Get user by ID |
| `POST` | `/api/v1/users` | `{"name", "email", "password"}` | any | Create user |
| `PUT` | `/api/v1/users/{id}` | `{"name"?, "email"?, "role"?}` | self / admin | Update user (role change: admin only) |
| `DELETE` | `/api/v1/users/{id}` | - | self / admin | Delete user |

### Posts (Read-only Public, Write Authenticated)

| Method | Path | Body | Roles | Description |
|--------|------|------|-------|-------------|
| `GET` | `/api/v1/posts?page=1&limit=20` | - | public | List all posts (paginated) |
| `GET` | `/api/v1/posts?user_id={id}&page=1&limit=20` | - | public | List posts by user (paginated) |
| `GET` | `/api/v1/posts/{id}` | - | public | Get post by ID |
| `POST` | `/api/v1/posts` | `{"title", "content"}` | any | Create post (user_id from token) |
| `PUT` | `/api/v1/posts/{id}` | `{"title"?, "content"?}` | owner / admin / editor | Update post |
| `DELETE` | `/api/v1/posts/{id}` | - | owner / admin / editor | Delete post |

### Comments (Read-only Public, Write Authenticated)

| Method | Path | Body | Roles | Description |
|--------|------|------|-------|-------------|
| `GET` | `/api/v1/comments?post_id={id}&page=1&limit=20` | - | public | List comments by post (paginated) |
| `GET` | `/api/v1/comments/{id}` | - | public | Get comment by ID |
| `POST` | `/api/v1/comments` | `{"post_id", "body"}` | any | Create comment (user_id from token) |
| `PUT` | `/api/v1/comments/{id}` | `{"body"?}` | owner / admin / editor | Update comment |
| `DELETE` | `/api/v1/comments/{id}` | - | owner / admin / editor | Delete comment |

## RBAC (Role-Based Access Control)

### Roles

| Role | Description |
|------|-------------|
| `admin` | Full access to all resources. Can manage users, edit/delete any content. |
| `editor` | Can edit/delete any post or comment (content moderation). Cannot manage users. |
| `user` | Standard user. Can create content and only modify their own resources. |

### Permissions Matrix

| Action | User | Editor | Admin |
|--------|------|--------|-------|
| Create post | Own | Any | Any |
| Edit/Delete post | Own only | Any | Any |
| Create comment | Own | Any | Any |
| Edit/Delete comment | Own only | Any | Any |
| Delete user | Self only | No | Any |
| Edit user role | No | No | Any |

### Authentication

All protected endpoints require a Bearer token. Read-only `GET` endpoints for posts and comments are public and do not require authentication:

```
Authorization: Bearer <access_token>
```

The token is obtained via `/api/v1/auth/login` (`/api/v1/auth/register` returns the created user, not tokens).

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
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"secret123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret123"}'

# Create a post (with auth token)
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{"title":"Hello World","content":"My first post"}'

# List posts with pagination
curl "http://localhost:8080/api/v1/posts?page=1&limit=10"

# List posts by user
curl "http://localhost:8080/api/v1/posts?user_id=<user-uuid>&page=1&limit=10"

# Refresh access token
curl -X POST http://localhost:8080/api/v1/auth/refresh \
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
| `403` | Forbidden (insufficient permissions) |
| `404` | Resource not found |
| `409` | Conflict (e.g. duplicate email) |
| `422` | Validation error |
| `500` | Internal server error |

## Database Schema

UUID primary keys with `gen_random_uuid()`, `TIMESTAMPTZ` timestamps, and cascade deletes:

```sql
users:          id, name, email (unique), password, role, created_at, updated_at
posts:          id, user_id (FK -> users), title, content, created_at, updated_at
comments:       id, post_id (FK -> posts), user_id (FK -> users), body, created_at, updated_at
refresh_tokens: id, user_id (FK -> users), token (unique), expires_at
```

Indexes on all foreign key columns and users.role for RBAC queries.

### ERD

```mermaid
erDiagram
    users {
        uuid id PK
        varchar name
        varchar email UK
        varchar password
        varchar role
        timestamptz created_at
        timestamptz updated_at
    }

    posts {
        uuid id PK
        uuid user_id FK
        varchar title
        text content
        timestamptz created_at
        timestamptz updated_at
    }

    comments {
        uuid id PK
        uuid post_id FK
        uuid user_id FK
        text body
        timestamptz created_at
        timestamptz updated_at
    }

    refresh_tokens {
        uuid id PK
        uuid user_id FK
        varchar token UK
        timestamptz expires_at
        timestamptz created_at
    }

    users ||--o{ posts : "creates"
    users ||--o{ comments : "creates"
    users ||--o{ refresh_tokens : "has"
    posts ||--o{ comments : "has"
```

## Structured Logging

All requests are logged as JSON via `log/slog`:

```json
{
  "time": "2026-08-18T12:00:00Z",
  "level": "INFO",
  "msg": "request",
  "method": "GET",
  "path": "/api/v1/posts",
  "status": 200,
  "duration": "1.2ms",
  "request_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
}
```

## Middleware Chain

Applied in order: Recovery -> RequestID -> Logger -> CORS -> MaxBodySize -> RequireAuth -> RequireRole

- **Recovery**: Catches panics and returns 500
- **RequestID**: Reads `X-Request-ID` header or generates UUID
- **Logger**: Logs each request with method, path, status, duration
- **CORS**: Sets permissive CORS headers for development
- **MaxBodySize**: Rejects request bodies over 1 MiB
- **RequireAuth**: Validates JWT token, sets user ID and role in context
- **RequireRole**: Checks user role against allowed roles (admin bypasses all checks)
