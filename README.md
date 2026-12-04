<div align="center">

# 🧱 starterkit-gin-dat

**Reusable Go + Gin API starter kit**

[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Gin Framework](https://img.shields.io/badge/Gin-v1.12-00ADD8?style=flat)](https://github.com/gin-gonic/gin)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](docs/CODING_STANDARDS.md)

[Features](#-features) • [Quick Start](#-quick-start) • [Documentation](#-documentation) • [Architecture](#-architecture) • [Testing](#-testing)

</div>

---

> **Disclaimer:** this project is a modified version of [bonarizki-dat/boilerplate-gin-dat](https://github.com/bonarizki-dat/boilerplate-gin-dat). It is upgraded to the latest Go version and adds Redis configuration support. Credit for the original design goes to its author; see [Origin & Changes](#-origin--changes) and [NOTICE](NOTICE).

## 📖 What is This?

A reusable Go + Gin starter for new API services. It ships with authentication, database connections, testing infrastructure, and a standard project structure out of the box.

### 💡 What the Foundation Provides

| Problem | Solution |
|---------|----------|
| ❌ Starting from zero for each project | ✅ Production-ready foundation with auth, DB, testing |
| ❌ Inconsistent code across projects | ✅ Enforced coding standards and design patterns |
| ❌ Poor documentation | ✅ 5000+ lines of comprehensive documentation |
| ❌ No testing examples | ✅ Complete test suite with examples |
| ❌ Security vulnerabilities | ✅ Built-in security best practices |
| ❌ AI agents breaking conventions | ✅ AI-friendly docs with critical rules |

### 🎁 What You Get

Start your next API project with:
- ✅ **JWT Authentication** - Login, register, refresh token, password reset ready to go
- ✅ **Clean Architecture** - Proven layered structure (Controllers → Services → Repositories)
- ✅ **Complete Documentation** - 5000+ lines covering every aspect
- ✅ **Testing Infrastructure** - Unit tests, integration tests, examples included
- ✅ **Security Built-in** - SQL injection prevention, password hashing, token security
- ✅ **Observability Ready** - Health checks, metrics, request tracing (<1% overhead)
- ✅ **Database Ready** - PostgreSQL with GORM, migrations, master-replica support
- ✅ **Docker Support** - Development and production configurations
- ✅ **AI-Ready** - Comprehensive guides for AI-assisted development

**Time to First API:** ~5 minutes instead of days 🚀

---

## ✨ Features

### Core Features

- 🔐 **JWT Authentication** - Secure login/register with refresh token mechanism and password reset
- 🏗️ **Clean Architecture** - Layered design with clear separation of concerns
- 🗄️ **GORM Integration** - PostgreSQL with master-replica configuration
- ✅ **Request Validation** - Built-in validation using go-playground/validator
- 📝 **Structured Logging** - Logrus integration with custom formatting
- 🔌 **Middleware Support** - CORS, Auth, Rate Limiting middleware
- 🛡️ **Rate Limiting** - Per-IP rate limiting to prevent abuse and brute force attacks
- 📊 **Observability** - Health checks, metrics, and request tracing (<1% overhead)
- ⚙️ **Environment Management** - Config validation, environment detection, secrets management
- 🗃️ **Database Migrations** - Versioned SQL migrations (golang-migrate), fail-fast on startup
- 🐳 **Docker Support** - Dev and prod Docker configurations with live reload
- 🧪 **Comprehensive Testing** - Service and controller test examples

### What Makes This Different

- 📚 **World-Class Documentation** - 5000+ lines covering standards, patterns, and AI guides
- 🤖 **AI-Friendly** - Specialized docs for AI-assisted development ([docs/00_AI_CRITICAL_RULES.md](docs/00_AI_CRITICAL_RULES.md))
- 🛡️ **Security First** - SQL injection prevention, secure password handling, token security
- 🎯 **Battle-Tested Patterns** - Proven in production environments
- 📏 **Enforced Standards** - File size limits, function limits, test coverage requirements
- 🧩 **Modular Design** - Easy to extend, hard to break

---

## 🚀 Quick Start

### Start a new project from this starter kit

```bash
git clone git@github.com:ahmad-ping-me/starterkit-gin-dat.git
cd starterkit-gin-dat

./scripts/new-project.sh <target-dir> <go-module-path> [app-name]

# example
./scripts/new-project.sh ../my-service github.com/my-org/my-service
```

The script copies the starter kit into `<target-dir>` and renames everything that identifies it:

| In the starter kit | Becomes |
|--------------------|---------|
| `github.com/ahmad-ping-me/starterkit-gin-dat` (Go module + imports) | `<go-module-path>` |
| `starterkit-gin-dat` (binary, Docker image, compose project, container names) | `<app-name>` (default: last segment of the module path) |
| `starterkit_gin_dat_` (Redis key prefix) | `<app_name>_` |
| `Starterkit Gin DAT API` (OpenAPI title) | `<App Name> API` |

It then runs `go mod tidy`, `go build ./...` and `git init`. Review the README, `.env.example` and the sample auth/user code, and remove what the new service does not need.

### Run the starter kit itself

```bash
# 1. Go to the project
cd starterkit-gin-dat

# 2. Copy environment file
cp .env.example .env

# 3. Start Postgres and Redis (the app exits at startup if either is unreachable)
docker compose -f .docker/docker-compose-local.yml up -d postgres redis

# 4. Point .env at them: MASTER_DB_NAME=db_app, MASTER_DB_USER=user_app,
#    MASTER_DB_PASSWORD=rahasia123 (same for REPLICA_*); host localhost, Redis 127.0.0.1:6379

# 5. Run the application
go run main.go

# ✅ Visit: http://localhost:8000/health
```

Or run everything in Docker with `make local` (see [Docker Development](#-docker-development)); then no `.env` database or Redis change is needed.

**Development seed data:** in `APP_ENV=development`, two demo users are seeded automatically on startup (idempotent — safe on every restart) so you can log in immediately:

| Email | Password |
|-------|----------|
| `admin@example.local` | `Password123!` |
| `user@example.local` | `Password123!` |

Never enabled outside development; see [internal/adapters/database/seeders/seeder.go](internal/adapters/database/seeders/seeder.go).

**Run tests:**
```bash
make test              # Unit tests
make test-coverage     # Tests with coverage report
```
See [tests/README.md](tests/README.md) for details.

**Important environment variables** (set in `.env` after copying from `.env.example`):

| Variable | Purpose |
|----------|---------|
| `SERVER_PORT` | HTTP port for `go run` (default `8000`); in Docker the container port is always fixed to `8000` |
| `JWT_SECRET` | Auth secret (min 32 chars; change in production) |
| `MASTER_DB_*` | PostgreSQL connection for main DB |
| `RATE_LIMIT_RPS`, `RATE_LIMIT_BURST` | Global API rate limit (defaults 100, 200) |

**Using Docker:**
```bash
# Local development: Postgres + Redis + app with live reload (http://localhost:8000)
make local

# Build the server image (dev/prod)
make build
```

**First API Call:**
```bash
# Register a user
curl -X POST http://localhost:8000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "SecurePass123!"
  }'

# ✅ You now have a working API with authentication!
```

**API documentation (Swagger):**  
When running with `DEBUG=true` (default in development), open [http://localhost:8000/swagger/](http://localhost:8000/swagger/) in your browser to view and try the API. The OpenAPI spec is maintained in [api/openapi.yaml](api/openapi.yaml); update that file to change the docs (no annotations in controller code).

---

## 📚 Documentation

> **🎯 For New Developers:** Start with the documentation to understand the architecture and coding standards.

### 📖 Reading Guide

**For AI Agents - START HERE ⚠️**

If you're an AI agent or using AI-assisted development:

1. **[docs/00_AI_CRITICAL_RULES.md](docs/00_AI_CRITICAL_RULES.md)** ⚠️ **READ FIRST** (100 lines)
   - Non-negotiable patterns (struct-based, response utilities)
   - Absolute rules that MUST be followed
   - **Skip this = Code rejected**

2. **[docs/AI_QUICK_REFERENCE.md](docs/AI_QUICK_REFERENCE.md)** (405 lines)
   - Quick templates for controllers, services, repositories
   - The 5 Commandments (size limits)
   - Testing checklist

3. **Use as Reference:**
   - [docs/CODING_STANDARDS.md](docs/CODING_STANDARDS.md) - Complete coding standards
   - [docs/DESIGN_PATTERNS.md](docs/DESIGN_PATTERNS.md) - Architecture patterns

**For Human Developers**

| Document | Purpose |
|----------|---------|
| [docs/README.md](docs/README.md) | Documentation navigation guide |
| [docs/DOCS_INDEX.md](docs/DOCS_INDEX.md) | Quick keyword lookup and line references |
| [docs/00_AI_CRITICAL_RULES.md](docs/00_AI_CRITICAL_RULES.md) | Critical rules summary (Tier 0–2) |
| [docs/CODING_STANDARDS.md](docs/CODING_STANDARDS.md) | Comprehensive coding standards |
| [docs/DESIGN_PATTERNS.md](docs/DESIGN_PATTERNS.md) | Architecture and design patterns |
| [docs/OBSERVABILITY.md](docs/OBSERVABILITY.md) | Health checks, metrics, request tracing |
| [docs/CONFIGURATION.md](docs/CONFIGURATION.md) | Environment management & validation |
| [docs/AUTHENTICATION.md](docs/AUTHENTICATION.md) | Auth flows and JWT usage |
| [docs/CONTRACTS.md](docs/CONTRACTS.md) | Stable contracts (response shape, auth, env) — avoid breaking changes |
| [tests/README.md](tests/README.md) | Test organization and structure |

**Quick Links:**
- 🏗️ [Architecture Overview](#-architecture)
- 🔐 [Authentication Guide](#-authentication-endpoints)
- 📊 [Observability Guide](docs/OBSERVABILITY.md) - Health checks, metrics, tracing
- ⚙️ [Configuration Guide](docs/CONFIGURATION.md) - Environment management
- 🧪 [Test Structure](tests/README.md)
- 📜 [Stable contracts](docs/CONTRACTS.md) - Response shape, auth, env; versioning policy
- 🗄️ [Database Migrations](internal/adapters/database/migrations/sql/README.md)
- 🐳 [Docker Setup](#-docker-development)

---

## 🏗️ Architecture

This service follows **Clean Architecture** principles with a layered approach:

```
┌─────────────────────────────────────────┐
│           HTTP Request                  │
└──────────────┬──────────────────────────┘
               │
        ┌──────▼──────┐
        │  Router     │  Route definitions
        └──────┬──────┘
               │
        ┌──────▼──────────┐
        │  Middleware     │  Auth, CORS, etc.
        └──────┬──────────┘
               │
        ┌──────▼──────────┐
        │  Controllers    │  HTTP handlers (thin layer)
        │  - Validate     │  Max 50 lines per function
        │  - Call Service │
        │  - Return JSON  │
        └──────┬──────────┘
               │
        ┌──────▼──────────┐
        │  Services       │  Business logic (fat layer)
        │  - Validation   │  Max 100 lines per function
        │  - Processing   │  Struct-based with DI
        │  - Orchestrate  │
        └──────┬──────────┘
               │
        ┌──────▼──────────┐
        │  Repositories   │  Data access (CRUD only)
        │  - Create       │  Function-based
        │  - Read         │  Return models
        │  - Update       │
        │  - Delete       │
        └──────┬──────────┘
               │
        ┌──────▼──────────┐
        │  Database       │  PostgreSQL + GORM
        └─────────────────┘
```

### Directory Structure

```
project/
├── internal/                   # Private application code
│   ├── adapters/              # External adapters (DB, cache)
│   │   └── database/          # GORM connection, versioned SQL migrations (golang-migrate)
│   ├── app/
│   │   ├── controllers/       # HTTP handlers (struct-based)
│   │   ├── dto/               # Data Transfer Objects
│   │   ├── middlewares/       # Gin middlewares (auth, CORS, rate limit, metrics)
│   │   ├── routers/           # One file per feature; index.go registers only
│   │   │   ├── index.go       # Calls Register*Routes only
│   │   │   ├── health_routes.go
│   │   │   └── auth_routes.go
│   │   └── services/          # Business logic; split features in subfolders
│   │       ├── auth/          # Auth service (split → subfolder, package auth)
│   │       │   ├── auth_service.go
│   │       │   └── auth_service_tokens.go
│   │       └── health_service.go
│   └── domain/
│       ├── models/            # Database entities (GORM)
│       └── repositories/      # Data access layer (function-based CRUD)
├── pkg/                       # Public reusable packages
│   ├── config/               # Configuration management
│   ├── logger/               # Logging infrastructure
│   ├── metrics/               # Prometheus-style metrics
│   ├── types/                # Shared types (response, errors)
│   └── utils/                # MUST use for all HTTP responses
│       ├── response.go       # Ok, Created, HandleErrors, HandleErrorsWithData, etc.
│       ├── validator.go      # Validation helpers
│       └── search.go         # Search/pagination utilities
├── tests/                    # ALL tests go here (not co-located)
│   ├── unit/                 # Unit tests (controllers, services, middlewares)
│   ├── integration/          # API and database integration tests
│   └── fixtures/             # Test data (JSON, etc.)
├── docs/                     # Documentation (standards, patterns, guides)
└── main.go                   # Application entry point
```

**Key Principles:**
- ✅ Controllers are thin (validation → call service → response via `pkg/utils`)
- ✅ Services contain all business logic; controllers never call repositories directly
- ✅ Repositories only do CRUD operations
- ✅ Routers: one file per feature (`*_routes.go`); `index.go` only calls `Register*Routes`
- ✅ **Split = subfolder:** When a service/controller/repository is split into multiple files, move all files for that feature into a new subfolder (e.g. `services/auth/`) with package name = folder name; parent folder keeps only single-file features. See [CODING_STANDARDS §1.1](docs/CODING_STANDARDS.md).
- ✅ No circular dependencies; dependency injection via constructors
- ❌ Controllers never access database or repository directly
- ❌ Repositories never contain business logic

---

## 🔐 API Endpoints

### Authentication Endpoints

#### Register a New User

```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "SecurePass123!"
}

# Response (201 Created)
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "a3d5e8f9b2c1d4e6f7a8b9c0d1e2f3a4...",
    "token_type": "Bearer"
  },
  "errors": null
}
```

#### Login

```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "SecurePass123!"
}

# Response (200 OK)
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com"
    },
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "a3d5e8f9b2c1d4e6f7a8b9c0d1e2f3a4...",
    "token_type": "Bearer"
  },
  "errors": null
}
```

#### Refresh Token

```bash
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "a3d5e8f9b2c1d4e6f7a8b9c0d1e2f3a4..."
}

# Response (200 OK)
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "b4e6f8a0c2d4e6f8a0b2c4d6e8f0a2b4...",
    "token_type": "Bearer"
  },
  "errors": null
}
```

#### Forgot Password

```bash
POST /api/v1/auth/forgot-password
Content-Type: application/json

{
  "email": "john@example.com"
}

# Response (200 OK)
{
  "success": true,
  "message": "Password reset initiated",
  "data": {
    "message": "Password reset instructions sent to email",
    "token": "c5d7e9f1a3b5c7d9e1f3a5b7c9d1e3f5..."  // Only in dev mode
  },
  "errors": null
}
```

**Note:** In production, the reset token should be sent via email, not in the response.

#### Logout (single session)

```bash
POST /api/v1/auth/logout
Content-Type: application/json

{
  "refresh_token": "a3d5e8f9b2c1d4e6f7a8b9c0d1e2f3a4..."
}

# Response (200 OK) - always, even if token was already revoked or never existed
{
  "success": true,
  "message": "Logout successful",
  "data": null,
  "errors": null
}
```

#### Logout All (all sessions)

```bash
POST /api/v1/logout-all
Authorization: Bearer <your-jwt-token>

# Response (200 OK)
{
  "success": true,
  "message": "Logged out from all devices successfully",
  "data": null,
  "errors": null
}
```

#### Reset Password

```bash
POST /api/v1/auth/reset-password
Content-Type: application/json

{
  "token": "c5d7e9f1a3b5c7d9e1f3a5b7c9d1e3f5...",
  "new_password": "NewSecurePass456!"
}

# Response (200 OK)
{
  "success": true,
  "message": "Password reset successfully",
  "data": null,
  "errors": null
}
```

### Protected Routes

Only `GET /api/v1/profile` and `POST /api/v1/logout-all` require JWT authentication; the `/api/v1/auth/*` routes are public:

```bash
GET /api/v1/profile
Authorization: Bearer <your-jwt-token>

# Response (200 OK)
{
  "success": true,
  "message": "Profile retrieved successfully",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com"
  },
  "errors": null
}
```

### Public Endpoints

- `GET /health` - Health check endpoint (returns database status, uptime)
- `GET /metrics` - Metrics endpoint (request counters, error rates, uptime)

**Standard Response Format:**
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... },
  "errors": null
}
```

---

## 🧪 Testing

Run the complete test suite:

```bash
# Run all tests
go test ./tests/...

# Run with coverage
go test -cover ./tests/...

# Generate HTML coverage report
go test -coverprofile=coverage.out ./tests/...
go tool cover -html=coverage.out

# Run specific test package
go test ./tests/unit/services/...

# Run with race detector
go test -race ./tests/...

# Run with verbose output
go test -v ./tests/...
```

**Test Coverage Goals:**
- Services: 70% minimum (85% target)
- Repositories: 70% minimum
- Controllers: 60% minimum
- Utils: 80% minimum

**Test Structure:**
```
tests/
├── unit/
│   ├── controllers/    # Controller HTTP tests
│   ├── services/       # Business logic tests
│   ├── repositories/   # Data access tests
│   └── utils/          # Utility tests
├── integration/
│   ├── api/           # End-to-end API tests
│   └── database/      # Database integration tests
└── fixtures/          # Test data (JSON, CSV)
```

**Example Test:**
```go
// tests/unit/services/auth_service_test.go
package services_test

import (
    "testing"
    "github.com/ahmad-ping-me/starterkit-gin-dat/internal/app/services/auth"
    "github.com/ahmad-ping-me/starterkit-gin-dat/internal/domain/repositories"
)

func TestAuthService_ValidateToken(t *testing.T) {
    authService := auth.NewAuthService(
        repositories.NewUserRepository(),
        repositories.NewRefreshTokenRepository(),
        nil, // EmailSender (optional)
    )

    tests := []struct {
        name    string
        token   string
        wantErr bool
    }{
        {"Invalid token", "invalid", true},
        {"Empty token", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := authService.ValidateToken(tt.token)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

See [tests/README.md](tests/README.md) for test organization and patterns.

---

## ⚙️ Configuration

### Environment Variables

Create `.env` file from `.env.example`:

```bash
cp .env.example .env
```

Configuration is read from process environment variables and the optional `.env` file; environment variables take precedence over `.env`. In containers you can therefore pass everything as environment variables without shipping a `.env` file.

**Essential Configuration:**

```env
# Server
JWT_SECRET=your-jwt-secret-min-32-chars-CHANGE-THIS
DEBUG=False                   # Set False in production
SERVER_HOST=0.0.0.0
SERVER_PORT=8000              # Only for `go run`; Docker always uses 8000
SERVER_TIMEZONE=UTC           # IANA name (e.g. Asia/Jakarta)
REQUEST_TIMEOUT_SECONDS=30    # Read/Write timeout per request
SERVER_SHUTDOWN_TIMEOUT=10    # Graceful shutdown wait (seconds)

# Database (Master)
MASTER_DB_NAME=your_database
MASTER_DB_USER=your_user
MASTER_DB_PASSWORD=your_password
MASTER_DB_HOST=localhost      # Overridden to `postgres` by docker-compose-local.yml
MASTER_DB_PORT=5432
MASTER_DB_LOG_MODE=True       # Set False in production

# Database (Replica) - Optional
REPLICA_DB_NAME=your_database
REPLICA_DB_USER=your_user
REPLICA_DB_PASSWORD=your_password
REPLICA_DB_HOST=localhost
REPLICA_DB_PORT=5432

# Redis (required, like Postgres)
REDIS_PREFIX=starterkit_gin_dat_
REDIS_HOST=127.0.0.1           # Overridden to `redis` by docker-compose-local.yml
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_SCHEME=tcp              # tcp or tls
```

**Security Notes:**
- ⚠️ Change `JWT_SECRET` in production (min 32 chars)
- ⚠️ Set `DEBUG=False` in production
- ⚠️ Set `MASTER_DB_LOG_MODE=False` in production
- ⚠️ Never commit `.env` to version control

Full reference: [.env.example](.env.example) and [docs/CONFIGURATION.md](docs/CONFIGURATION.md).

### Database Configuration

**Local Development:**
```env
MASTER_DB_HOST=localhost
```

**Docker Development (`make local`):**

No `.env` change needed: [.docker/docker-compose-local.yml](.docker/docker-compose-local.yml) overrides `MASTER_*`/`REPLICA_*` to the Postgres container (`postgres`, db `db_app`, user `user_app`, password `rahasia123`) and `REDIS_*` to the Redis container (`redis:6379`, DB `0`, `tcp`, prefix `starterkit_gin_dat_`). See [Docker Development](#-docker-development) for the full list.

**Master-Replica Setup:**
- Master for writes (INSERT, UPDATE, DELETE)
- Replica for reads (SELECT)
- Automatic failover support

### JWT Configuration

```env
JWT_SECRET=your-jwt-secret-key-min-32-characters
```

- Access token expiry: 15 minutes (`ACCESS_TOKEN_TTL_MINUTES`)
- Refresh token expiry: 7 days (`REFRESH_TOKEN_TTL_DAYS`), hashed at rest and rotated on every use
- Algorithm: HS256
- Claims: user_id, email, exp, iat

---

## 🐳 Docker Development

The container port is **always 8000** in every environment (local, dev, prod).

| File | Used for |
|---|---|
| [.docker/Dockerfile-local](.docker/Dockerfile-local) + [.docker/docker-compose-local.yml](.docker/docker-compose-local.yml) | Local development with live reload (Air) |
| [.docker/Dockerfile](.docker/Dockerfile) | Production server |
| [.docker/Dockerfile-dev](.docker/Dockerfile-dev) | Development server — **must stay identical to `Dockerfile`** |
| [.docker/config/start.sh](.docker/config/start.sh) | Entrypoint of the server image |

### Local Development with Live Reload

```bash
# Copies .env.example to .env if .env is missing, then builds and starts the stack
make local

# Follow the app log (Air rebuild output and request logs)
docker logs -f starterkit-gin-dat-server
```

[.docker/docker-compose-local.yml](.docker/docker-compose-local.yml) (compose project `starterkit-gin-dat-local`) starts three services on the `network-app` bridge network:

| Service | Container | Image | Host port | Notes |
|---|---|---|---|---|
| `postgres` | `starterkit-gin-dat-postgres` | `postgres:18-bookworm` | `5432` | db `db_app`, user `user_app`, password `rahasia123`; healthcheck `pg_isready` |
| `redis` | `starterkit-gin-dat-redis` | `redis:8.8.4-alpine` | `6379` | AOF persistence (`--appendonly yes`), no password; healthcheck `redis-cli ping` |
| `server` | `starterkit-gin-dat-server` | built from [.docker/Dockerfile-local](.docker/Dockerfile-local) | `8000` | starts only after Postgres and Redis are healthy |

**Access Services:**
- API: [http://localhost:8000](http://localhost:8000) (health: [http://localhost:8000/health](http://localhost:8000/health))
- PostgreSQL: `localhost:5432`, database `db_app`, user `user_app`, password `rahasia123`
- Redis: `localhost:6379` (no password, DB `0`)

The host ports are fixed, so stop any local Postgres/Redis on 5432/6379 (or another project started from this kit) before `make local`.

**Configuration of the `server` container.** It loads `../.env` (`env_file`, required), then the compose `environment:` block overrides these values, so they always point at the containers regardless of `.env`:

| Variable | Value in the container |
|---|---|
| `TZ` | `Asia/Jakarta` |
| `SERVER_HOST` / `SERVER_PORT` | `0.0.0.0` / `8000` |
| `MASTER_DB_*`, `REPLICA_DB_*` | host `postgres`, port `5432`, db `db_app`, user `user_app`, password `rahasia123`, SSL `disable` (replica = the same Postgres) |
| `REDIS_HOST` / `REDIS_PORT` / `REDIS_DB` / `REDIS_SCHEME` | `redis` / `6379` / `0` / `tcp` |
| `REDIS_PREFIX` | `starterkit_gin_dat_` |

Everything else (`JWT_SECRET`, `APP_ENV`, `REDIS_PASSWORD`, rate limits, CORS, ...) comes from `.env`. `TZ` sets the container clock only; the app timezone is still `SERVER_TIMEZONE`.

**How live reload works.** [.docker/Dockerfile-local](.docker/Dockerfile-local) is `golang:1.27.3-alpine` with [Air](https://github.com/air-verse/air) `v1.67.4` installed (bump both together; Air v1.67.4 needs Go >= 1.26) and `CMD ["air"]`. The project root is bind-mounted at `/app`, so the container runs your working copy, not the files copied at build time. Air ([.air.toml](.air.toml)) watches `.go`, `.yaml` and `.env` files, rebuilds to `./tmp/main` (gitignored) and restarts the app. Go module and build caches live in the named volumes `go-mod-cache` and `go-build-cache`, so rebuilds stay fast across restarts.

| Change | What to do |
|---|---|
| `.go` file | Nothing, Air rebuilds and restarts automatically |
| New migration (`.sql`) | `docker restart starterkit-gin-dat-server`: Air does not watch `.sql`; migrations are embedded at build time and applied at startup |
| `.env` | `make local` (recreates the container so `env_file` is read again) |
| `go.mod` / `.docker/Dockerfile-local` | `make local` (rebuilds the image) |

**Data and cleanup.** Postgres data lives in the `postgres_data` volume and Redis data in `redis_data`. `make local-down` stops the stack and keeps them; `make clean` also removes all volumes (database, Redis, Go caches).

### Server Image (dev/prod)

```bash
# Build the server image (multi-stage, non-root, ~60MB)
make build

# Run it
docker run -d -p 8000:8000 --env-file /path/server.env starterkit-gin-dat:latest
```

`start.sh` accepts configuration as plain environment variables, or as a `.env` via `ENV_FILE` (file path or base64) or `ENV_CONTENT` (raw content). `SERVER_PORT` is ignored inside the container (fixed to 8000).

**Docker Commands:**
- `make local` - Local development with live reload (Air)
- `make local-down` - Stop the local stack (data kept)
- `make clean` - Stop the local stack and remove its volumes
- `make build` - Build the server image
- `make test-server-image` - Build and verify the server image end to end (Dockerfile = Dockerfile-dev, port 8000, `start.sh` config modes)

---

## 🗄️ Database Migrations

### Automatic on Startup

SQL migration files are embedded in the binary and applied with `golang-migrate` when the app starts ([migration.go](internal/adapters/database/migrations/migration.go)). If a migration fails, the app exits instead of serving traffic on an outdated schema. No migration files need to be shipped next to the binary.

### Manual Commands

Uses SQL migration files with `golang-migrate` CLI (rollback, version, scaffolding):

```bash
# Install golang-migrate
brew install golang-migrate  # macOS
# or
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
export DATABASE_URL="postgres://user:pass@localhost:5432/dbname?sslmode=disable"
migrate -database ${DATABASE_URL} -path internal/adapters/database/migrations/sql up

# Rollback last migration
migrate -database ${DATABASE_URL} -path internal/adapters/database/migrations/sql down 1

# Create new migration
migrate create -ext sql -dir internal/adapters/database/migrations/sql -seq create_new_table
```

**Migration Files:**
```
internal/adapters/database/migrations/sql/
├── 000001_create_users_table.up.sql
├── 000001_create_users_table.down.sql
├── 000002_create_posts_table.up.sql
└── 000002_create_posts_table.down.sql
```

See [migrations README](internal/adapters/database/migrations/sql/README.md) for detailed guide.

---

## 🚀 Deployment

### Prerequisites

- Go 1.25+
- PostgreSQL 13+
- Docker (optional)

### Production Checklist

```bash
□ Update .env with production values
□ Set DEBUG=False
□ Set strong JWT_SECRET (min 32 chars)
□ Set MASTER_DB_LOG_MODE=False
□ Configure SSL for database
□ Run database migrations
□ Set up monitoring and logging
□ Configure reverse proxy (nginx)
□ Set up SSL/TLS certificates
□ Set CORS_ALLOWED_ORIGINS to your frontend domain(s) (required in production, no wildcard)
□ Set TRUSTED_PROXIES to your reverse proxy IP(s)
```

**Runtime behavior (sudah tersedia):**
- **Graceful shutdown:** SIGTERM/SIGINT → server drain in-flight requests, DB close (timeout via `SERVER_SHUTDOWN_TIMEOUT`, default 10s).
- **Request timeout:** `ReadTimeout`/`WriteTimeout` di `http.Server` (default 30s, env `REQUEST_TIMEOUT_SECONDS`).

### Build for Production

```bash
# Build binary
go build -o api main.go

# Run binary
./api

# Or build the Docker server image
make build
```

### Environment Variables (Production)

```env
DEBUG=False
JWT_SECRET=super-long-jwt-secret-key-min-32-chars
MASTER_DB_LOG_MODE=False
MASTER_SSL_MODE=require
REQUEST_TIMEOUT_SECONDS=30
SERVER_SHUTDOWN_TIMEOUT=10
```

---

## 📦 Tech Stack

### Core Framework
- **[Gin](https://github.com/gin-gonic/gin)** - High-performance HTTP web framework
- **[GORM](https://github.com/go-gorm/gorm)** - Fantastic ORM library for Golang
- **[Viper](https://github.com/spf13/viper)** - Configuration management

### Authentication & Security
- **[JWT-Go](https://github.com/golang-jwt/jwt)** - JSON Web Token implementation
- **[Bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)** - Password hashing

### Validation & Logging
- **[Validator](https://github.com/go-playground/validator)** - Struct validation
- **[Logrus](https://github.com/sirupsen/logrus)** - Structured logging

### Testing
- **[Testify](https://github.com/stretchr/testify)** - Testing toolkit with assertions

### Development Tools
- **[Air](https://github.com/air-verse/air)** - Live reload for Go apps
- **[golang-migrate](https://github.com/golang-migrate/migrate)** - Database migrations

---

## 🎯 Project Standards

### The 5 Commandments

```
1. 📏 File >300 lines?        → STOP. Split it.
2. 📐 Function >100 lines?    → STOP. Extract functions.
3. 🧪 No tests?               → STOP. Write tests first.
4. ❌ Error ignored (_, _)?   → STOP. Handle it.
5. 📝 Exported without docs?  → STOP. Document it.
```

**Violate = Code Rejected**

### Code Quality Standards

- ✅ All controllers MUST be struct-based (NOT standalone functions)
- ✅ All services MUST be struct-based (NOT standalone functions)
- ✅ All responses MUST use `utils.Ok/Created/etc` (NOT `c.JSON`)
- ✅ All tests MUST be in `tests/` directory (NOT co-located)
- ✅ File size MAX 300 lines
- ✅ Function size MAX 100 lines
- ✅ Test coverage MIN 70% for services

See [docs/00_AI_CRITICAL_RULES.md](docs/00_AI_CRITICAL_RULES.md) for complete rules.

---

## 🤝 Contributing

We welcome contributions! Please follow our standards:

**Before Contributing:**
1. Read [docs/00_AI_CRITICAL_RULES.md](docs/00_AI_CRITICAL_RULES.md)
2. Read [docs/CODING_STANDARDS.md](docs/CODING_STANDARDS.md)
3. Check existing issues and PRs

**Contribution Process:**
1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Follow coding standards (struct-based, response utilities, etc.)
4. Write tests (minimum 70% coverage)
5. Commit with clear messages
6. Push to branch
7. Open Pull Request

**Pull Request Requirements:**
- ✅ All tests passing
- ✅ Code follows standards
- ✅ Documentation updated
- ✅ No linter errors
- ✅ Test coverage maintained

---

## 📜 Origin & Changes

This project is based on [bonarizki-dat/boilerplate-gin-dat](https://github.com/bonarizki-dat/boilerplate-gin-dat) and keeps its architecture, conventions and documentation. Changes made on top of it:

- **Latest Go version:** Go 1.27.3 (`go.mod`, `golang:1.27.3-alpine` Docker images, Air `v1.67.4`)
- **Redis support:** `REDIS_*` configuration validated at startup, go-redis v9 adapter (fail-fast if unreachable), `CacheService` with automatic key prefixing, Redis status in `/health`, a `redis` service in `docker-compose-local.yml`, and unit/integration tests
- **Reusable starter kit:** project-neutral names and [scripts/new-project.sh](scripts/new-project.sh) to create a new service from it

The full list of changes is in the git history. The original copyright and the Apache License 2.0 still apply; see [NOTICE](NOTICE).

---

## 📝 License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

---

## 💬 Support

**Issues & Questions:**
- 🐛 [Report Bug](https://github.com/ahmad-ping-me/starterkit-gin-dat/issues)
- 💡 [Request Feature](https://github.com/ahmad-ping-me/starterkit-gin-dat/issues)
- 📖 [Read Documentation](docs/README.md)

**Resources:**
- [Documentation Guide](docs/README.md)
- [Critical Rules](docs/00_AI_CRITICAL_RULES.md)
- [Coding Standards](docs/CODING_STANDARDS.md)
- [Design Patterns](docs/DESIGN_PATTERNS.md)
- [Observability Guide](docs/OBSERVABILITY.md)
- [Configuration Guide](docs/CONFIGURATION.md)
- [Test Structure](tests/README.md)

---

## ⭐ Acknowledgments

- [bonarizki-dat/boilerplate-gin-dat](https://github.com/bonarizki-dat/boilerplate-gin-dat), the original boilerplate this project is built on
- Gin Framework team for the excellent HTTP framework
- GORM team for the powerful ORM
- All contributors to the open-source packages used

---

<div align="center">

**Built with ❤️ by the team**

**[⬆ Back to Top](#-starterkit-gin-dat)**

</div>
