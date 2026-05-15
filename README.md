# Go Fiber REST API Boilerplate

A production-ready REST API boilerplate built with **Go Fiber v3**, **GORM**, and **PostgreSQL**.

## Architecture

```
Handler (HTTP) → Service (Business Logic) → Repository (Data Access) → PostgreSQL
```

## Project Structure

```text
api-go-fiber/
├── cmd/api/main.go              # Application entry point
├── internal/
│   ├── config/                  # Environment configuration
│   ├── database/                # Database connection (GORM + PostgreSQL)
│   ├── domain/
│   │   ├── model/               # GORM models
│   │   └── dto/                 # Request/Response DTOs
│   ├── handler/                 # HTTP handlers (controllers)
│   ├── middleware/              # Fiber middleware (CORS, Logger, etc.)
│   ├── repository/              # Data access layer (interfaces + implementations)
│   ├── router/                  # Route registration
│   └── service/                 # Business logic layer
├── pkg/response/                # Standardized API response helpers
├── .env.example                 # Environment variable template
└── go.mod                       # Go module definition
```

## Getting Started

### Prerequisites

- **Go 1.23+**
- **PostgreSQL** running locally or remotely

### Setup

1. **Clone and navigate to the project:**
   ```bash
   cd api-go-fiber
   ```

2. **Copy the environment file:**
   ```bash
   cp .env.example .env
   ```

3. **Update `.env` with your database credentials.**

4. **Install dependencies:**
   ```bash
   go mod tidy
   ```

5. **Run the server:**
   ```bash
   go run cmd/api/main.go
   ```

The server will start on `http://localhost:3000`.

## API Endpoints

| Method | Endpoint             | Description       |
|--------|----------------------|-------------------|
| GET    | `/api/health`        | Health check      |
| POST   | `/api/v1/users`      | Create a user     |
| GET    | `/api/v1/users`      | List all users    |
| GET    | `/api/v1/users/:id`  | Get user by ID    |
| PUT    | `/api/v1/users/:id`  | Update a user     |
| DELETE | `/api/v1/users/:id`  | Delete a user     |

### Query Parameters (GET /api/v1/users)

| Parameter | Default | Description          |
|-----------|---------|----------------------|
| `page`    | `1`     | Page number          |
| `limit`   | `10`    | Items per page       |

### Request Body Examples

**Create User (POST /api/v1/users):**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "secret123"
}
```

**Update User (PUT /api/v1/users/:id):**
```json
{
  "name": "John Updated",
  "email": "john.new@example.com"
}
```

### Response Format

All responses follow this structure:
```json
{
  "success": true,
  "message": "Description of the result",
  "data": {}
}
```

## Adding a New Module

1. Create model in `internal/domain/model/`
2. Create DTOs in `internal/domain/dto/`
3. Create repository in `internal/repository/` (interface + implementation)
4. Create service in `internal/service/`
5. Create handler in `internal/handler/`
6. Register routes in `internal/router/router.go`
7. Wire up dependencies in `cmd/api/main.go`

## Middleware

| Middleware  | Description                              |
|-------------|------------------------------------------|
| **Recover** | Recovers from panics, returns 500        |
| **RequestID** | Adds unique `X-Request-ID` header      |
| **Logger**  | Logs method, path, status, and latency   |
| **CORS**    | Configurable cross-origin resource sharing |
