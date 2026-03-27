# Redis-Golang — Production REST API with Method Tracking

[![Go Version](https://img.shields.io/badge/Go-1.23-blue.svg)](https://golang.org)
[![Redis](https://img.shields.io/badge/Redis-7.x-red.svg)](https://redis.io)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

---

## 1. Project Overview

**Redis-Golang** is a production-quality REST API server written in Go that uses **Redis** as its primary datastore. The project demonstrates:

- Clean architecture with clear separation of concerns
- Full CRUD API for a `User` resource
- **Method Tracking System** — every HTTP request is captured and persisted to a Redis Stream in real time
- Structured logging, panic recovery, request-ID propagation, and graceful shutdown
- Dependency injection throughout — no global state

---

## 2. Architecture Explanation

The project follows **Clean Architecture** (Ports & Adapters):

```
HTTP Request
     │
     ▼
┌────────────────────────────┐
│  Middleware Layer           │  request-ID, logger, recovery, tracker
└────────────┬───────────────┘
             │
             ▼
┌────────────────────────────┐
│  Handlers (Delivery)        │  decode JSON → call service → encode JSON
└────────────┬───────────────┘
             │
             ▼
┌────────────────────────────┐
│  Services (Use Cases)       │  validation, business rules
└────────────┬───────────────┘
             │
             ▼
┌────────────────────────────┐
│  Repositories (Data)        │  Redis persistence
└────────────────────────────┘
```

**Dependency flow is always downward.** Upper layers depend on interfaces; lower layers implement them.

---

## 3. Folder Structure

```
redis-golang/
├── cmd/
│   └── server/
│       └── main.go              # Entry point: wires everything together
│
├── internal/
│   ├── config/
│   │   └── config.go            # Loads config from environment variables
│   ├── models/
│   │   ├── user.go              # User domain model + DTOs
│   │   └── tracking.go          # TrackingLog model
│   ├── repository/
│   │   ├── errors.go            # Sentinel errors (ErrNotFound)
│   │   ├── user_repository.go   # Redis-backed user CRUD
│   │   └── tracking_repository.go # Redis Stream tracking store
│   ├── services/
│   │   ├── errors.go            # Sentinel errors (ErrNotFound, ErrValidation)
│   │   ├── user_service.go      # User business logic
│   │   ├── tracking_service.go  # Tracking orchestration
│   │   └── health_service.go    # Redis liveness check
│   ├── handlers/
│   │   ├── response.go          # Shared JSON response helpers
│   │   ├── user_handler.go      # POST/GET/DELETE /users
│   │   ├── health_handler.go    # GET /health
│   │   └── tracking_handler.go  # GET /tracking/logs
│   ├── middleware/
│   │   ├── request_id.go        # Injects X-Request-ID
│   │   ├── logger.go            # Structured request logging
│   │   └── recovery.go          # Panic recovery
│   └── tracker/
│       └── tracker.go           # Async request metrics → Redis Stream
│
├── pkg/
│   └── redis/
│       └── client.go            # Reusable Redis client factory
│
├── routes/
│   └── router.go                # chi router wiring
│
├── scripts/
│   └── setup.sh                 # Bootstrap helper
│
├── tests/
│   ├── user_service_test.go     # Unit tests for service layer
│   └── handler_test.go          # Integration tests for HTTP handlers
│
├── .env.example                 # Environment variable template
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## 4. Redis Usage

Redis is used as the **sole datastore**. Two data structures are in play:

| Purpose | Redis Structure | Key Pattern |
|---|---|---|
| User storage | JSON string (`SET`/`GET`) | `user:<uuid>` |
| User index | Set (`SADD`/`SMEMBERS`) | `users:index` |
| Request tracking | Redis Stream (`XADD`/`XREVRANGE`) | `tracking:stream` |

### User Storage
Each user is serialised as JSON and stored at `user:<id>`. A Redis Set at `users:index` keeps track of all IDs, enabling `FindAll` without a full keyspace scan.

### Redis Stream for Tracking
Every HTTP request appends one entry to the `tracking:stream` stream (approximate max length: 10 000 entries). The stream provides ordering, consumer-group support, and built-in retention.

---

## 5. Method Tracking Explanation

The `tracker.Tracker` middleware wraps every HTTP handler:

1. Starts a timer when the request arrives
2. Calls the next handler
3. After the response is written, captures: `endpoint`, `method`, `status_code`, `duration_ms`, `timestamp`, `request_id`, `user_agent`, `remote_addr`
4. Fires an **async goroutine** to call `TrackingService.Record()`, which writes to the Redis Stream — so tracking never blocks the HTTP response

Example entry stored in `tracking:stream`:

```json
{
  "request_id": "e3f6a1c2-...",
  "endpoint": "/users",
  "method": "GET",
  "status_code": 200,
  "duration_ms": 18,
  "timestamp": "2026-03-27T00:09:40Z",
  "user_agent": "curl/8.4.0",
  "remote_addr": "127.0.0.1:52341"
}
```

You can query all recent logs via:
```
GET /tracking/logs?limit=50
```

---

## 6. Setup Instructions

### Prerequisites

| Tool | Version |
|---|---|
| Go | 1.23+ |
| Redis | 7.x |

### Install Go (Windows)
Download and run the installer from https://go.dev/dl/.  
Verify: `go version`

### Install Redis (Windows)

**Option A — Docker (recommended)**
```bash
docker run -d --name redis -p 6379:6379 redis:7-alpine
```

**Option B — WSL 2**
```bash
sudo apt update && sudo apt install -y redis-server
sudo service redis-server start
redis-cli ping   # should reply PONG
```

**Option C — Windows native binary**  
Download from https://github.com/microsoftarchive/redis/releases (or use Memurai).

### Clone and Configure

```bash
# 1. Clone
git clone https://github.com/your-org/redis-golang.git
cd redis-golang

# 2. Copy environment template
copy .env.example .env        # Windows
# cp .env.example .env        # Linux/macOS

# 3. Edit .env as needed (see section 7)

# 4. Download dependencies
go mod download
```

---

## 7. Environment Configuration

Copy `.env.example` to `.env` and adjust values:

```env
# Application
APP_PORT=8080
APP_ENV=development
APP_NAME=redis-golang

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE_CONNS=5
REDIS_DIAL_TIMEOUT=5
REDIS_READ_TIMEOUT=3
REDIS_WRITE_TIMEOUT=3
REDIS_MAX_RETRIES=3

# Logging (debug | info | warn | error)
LOG_LEVEL=info
```

> **Security note**: Never commit a `.env` file containing real passwords to version control.

---

## 8. How to Run the Application

### Using `go run` (development)
```bash
# Windows (PowerShell)
& "C:\Program Files\Go\bin\go.exe" run ./cmd/server/main.go

# Linux / macOS
go run ./cmd/server/main.go
```

### Using Makefile (Linux/macOS)
```bash
make run          # start server
make build        # compile binary to ./bin/redis-golang
make test         # run all tests
make lint         # static analysis (requires staticcheck)
```

### Using compiled binary
```bash
# Build
go build -o bin/redis-golang ./cmd/server/main.go

# Run (Windows)
.\bin\redis-golang.exe

# Run (Linux/macOS)
./bin/redis-golang
```

You should see:
```
INFO  server starting  {"port": "8080", "env": "development"}
INFO  redis connected  {"addr": "localhost:6379"}
```

---

## 9. API Documentation

All responses follow the envelope:
```json
{
  "success": true|false,
  "message": "optional human message",
  "data": { ... },
  "error": "error description (on failure)"
}
```

### Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Redis liveness check |
| `POST` | `/users` | Create a user |
| `GET` | `/users` | List all users |
| `GET` | `/users/{id}` | Get user by ID |
| `DELETE` | `/users/{id}` | Delete user by ID |
| `GET` | `/tracking/logs?limit=N` | Retrieve recent request logs |

---

### `GET /health`
```bash
curl http://localhost:8080/health
```
```json
{ "success": true, "status": { "redis": "ok" } }
```

---

### `POST /users`
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Smith", "email": "alice@example.com"}'
```
```json
{
  "success": true,
  "message": "user created successfully",
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "name": "Alice Smith",
    "email": "alice@example.com",
    "created_at": "2026-03-27T00:09:40Z"
  }
}
```

---

### `GET /users`
```bash
curl http://localhost:8080/users
```
```json
{
  "success": true,
  "data": [
    {
      "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
      "name": "Alice Smith",
      "email": "alice@example.com",
      "created_at": "2026-03-27T00:09:40Z"
    }
  ]
}
```

---

### `GET /users/{id}`
```bash
curl http://localhost:8080/users/f47ac10b-58cc-4372-a567-0e02b2c3d479
```
```json
{
  "success": true,
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "name": "Alice Smith",
    "email": "alice@example.com",
    "created_at": "2026-03-27T00:09:40Z"
  }
}
```

---

### `DELETE /users/{id}`
```bash
curl -X DELETE http://localhost:8080/users/f47ac10b-58cc-4372-a567-0e02b2c3d479
```
```json
{ "success": true, "message": "user deleted successfully" }
```

---

### `GET /tracking/logs`
```bash
curl "http://localhost:8080/tracking/logs?limit=5"
```
```json
{
  "success": true,
  "data": [
    {
      "request_id": "e3f6a1c2-9b4d-...",
      "endpoint": "/users",
      "method": "POST",
      "status_code": 201,
      "duration_ms": 14,
      "timestamp": "2026-03-27T00:09:40Z",
      "user_agent": "curl/8.4.0",
      "remote_addr": "127.0.0.1:52341"
    }
  ]
}
```

---

## 10. Example Redis Stored Data

### User (String key)
```
127.0.0.1:6379> GET user:f47ac10b-58cc-4372-a567-0e02b2c3d479
"{\"id\":\"f47ac10b-58cc-4372-a567-0e02b2c3d479\",\"name\":\"Alice Smith\",\"email\":\"alice@example.com\",\"created_at\":\"2026-03-27T00:09:40Z\"}"
```

### User Index (Set)
```
127.0.0.1:6379> SMEMBERS users:index
1) "f47ac10b-58cc-4372-a567-0e02b2c3d479"
```

### Tracking Stream
```
127.0.0.1:6379> XREVRANGE tracking:stream + - COUNT 1
1) 1) "1743033380000-0"
   2) 1) "payload"
      2) "{\"request_id\":\"e3f6a1c2...\",\"endpoint\":\"/users\",\"method\":\"GET\",\"status_code\":200,\"duration_ms\":18,\"timestamp\":\"2026-03-27T00:09:40Z\"}"
```

---

## 11. Running Tests

```bash
# All tests
go test ./... -v

# With race detector
go test ./... -race -v

# Specific package
go test ./tests/... -v
```

---

## 12. Troubleshooting

| Problem | Solution |
|---|---|
| `redis: ping failed: connection refused` | Redis is not running. Start it with `docker run -d -p 6379:6379 redis:7-alpine` |
| `go: command not found` | Add Go bin dir to PATH: `export PATH=$PATH:/usr/local/go/bin` |
| `validation error: ...` | Check that `name` (min 2 chars) and `email` (valid format) are provided |
| Port already in use | Change `APP_PORT` in `.env` |
| Tracking logs missing | Redis stream may be empty — make at least one API request first |

---

## AI Generation Prompt

> The following prompt was used to generate this project, ensuring the repository is fully reproducible:

```
You are a senior backend engineer and Golang architect.

Your task is to generate a complete production-quality Golang project that integrates Redis and implements method tracking.

The project must follow clean architecture principles, best practices, and safe coding standards.

The output must include full source code, folder structure, documentation, and a README.md.

GENERAL REQUIREMENTS
Language: Golang (latest stable version)
Main datastore: Redis
Use a stable Redis Go client.
The application must be structured as a REST API server.

PROJECT ARCHITECTURE
Follow a clean architecture pattern with clear separation of concerns.
Use the following structure:
  cmd/server/main.go
  internal/ config/ models/ repository/ services/ handlers/ middleware/ tracker/
  pkg/redis/
  routes/
  scripts/
  tests/
  Root files: go.mod go.sum Makefile .env.example README.md

CORE FEATURES

1. Redis Integration
   - create reusable Redis client
   - connection pooling
   - configurable timeout
   - environment configuration
   Redis will be used for: storing user data, storing method tracking logs

2. REST API
   Create these endpoints: POST /users, GET /users, GET /users/{id}, DELETE /users/{id}
   User model: id name email created_at

3. Method Tracking System
   Implement a middleware that tracks every HTTP request.
   Each request must log: endpoint method status_code execution_time_ms timestamp request_id
   Tracking data must be stored in Redis using either Redis Stream or Redis List

4. Middleware
   Include middleware for: request tracking, request ID generation, logging, panic recovery

5. Configuration
   Use environment variables.
   Provide .env.example containing:
     APP_PORT=8080, REDIS_HOST=localhost, REDIS_PORT=6379, REDIS_PASSWORD=, REDIS_DB=0

6. Code Quality
   SOLID principles, dependency injection, clean code naming, proper error handling,
   context timeout for Redis operations, structured logging, graceful shutdown

7. Security Best Practices
   input validation, JSON response standards, error wrapping, no hardcoded credentials

8. Additional Endpoint: GET /health (checks Redis connectivity)

9. Makefile commands: make run, make build, make test, make lint

10. Testing: unit test for service layer, basic API handler test

At the end of README.md include a section "AI Generation Prompt" containing this full prompt.
```
