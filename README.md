# Task Management Service

A scalable RESTful Task Management Service built in Go demonstrating API design, persistence, concurrency, authentication, and clean architecture.

## Features

- **RESTful API**: Full CRUD operations for tasks
- **Authentication & Authorization**: JWT-based authentication with role-based access control
- **Persistence**: PostgreSQL database using GORM ORM
- **Background Worker**: Automatic task completion after configurable delay
- **Clean Architecture**: Separation of concerns with handlers, services, repositories, and models
- **Configuration**: Environment-based configuration via `config.yaml`
- **Error Handling**: Consistent JSON error responses with proper HTTP status codes
- **Validation**: Request validation using Gin binding
- **Pagination**: List tasks with pagination support
- **Unit Tests**: Comprehensive test coverage using testify

## Project Structure

```
task-management-service/
├── cmd/
│   ├── api/main.go           # API server entry point
│   └── worker/main.go        # Background worker entry point
├── internal/
│   ├── config/               # Configuration loading
│   ├── handlers/             # HTTP request handlers
│   ├── middleware/           # Authentication middleware
│   ├── models/               # Data models
│   ├── repository/           # Data access layer
│   └── service/              # Business logic
├── pkg/
│   └── database/             # Database connection
├── config.yaml               # Configuration file
├── Dockerfile                # Docker configuration
├── go.mod                    # Go module file
└── README.md                 # This file
```

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register a new user |
| POST | `/api/v1/auth/login` | Login and get JWT token |

### Tasks

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/tasks` | Create a new task | Yes |
| GET | `/api/v1/tasks` | List all tasks (paginated) | Yes |
| GET | `/api/v1/tasks/:id` | Get task by ID | Yes |
| PUT | `/api/v1/tasks/:id` | Update a task | Yes |
| DELETE | `/api/v1/tasks/:id` | Delete a task | Yes |

### Users

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/users/profile` | Get current user profile | Yes |
| GET | `/api/v1/users/:id` | Get user by ID (admin only) | Yes |

### Health

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check endpoint |

## Request/Response Examples

### Create Task

**Request:**
```bash
POST /api/v1/tasks
Authorization: Bearer <token>

{
  "title": "Complete assignment",
  "description": "Finish the Go programming assignment"
}
```

**Response:**
```json
{
  "id": "uuid-here",
  "title": "Complete assignment",
  "description": "Finish the Go programming assignment",
  "status": "pending",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### List Tasks

**Request:**
```bash
GET /api/v1/tasks?page=1&page_size=10
Authorization: Bearer <token>
```

**Response:**
```json
{
  "tasks": [
    {
      "id": "uuid-1",
      "title": "Task 1",
      "description": "Description 1",
      "status": "pending",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

## Configuration

The application uses `config.yaml` for configuration:

```yaml
# Server Configuration
server:
  host: "0.0.0.0"
  port: "8080"

# Database Configuration (PostgreSQL)
database:
  host: "localhost"
  port: 5432
  username: "postgres"
  password: "postgres"
  name: "task_management"
  sslmode: "disable"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5m

# JWT Configuration
jwt:
  secret: "your-secret-key-change-in-production"
  expiry: 24h

# Worker Configuration
worker:
  auto_complete_delay: 5m
  workers_count: 5
  queue_size: 100
```

## Running the Application

### Prerequisites

- Go 1.21+
- PostgreSQL 14+

### Local Development

1. Start PostgreSQL and create a database:
```sql
CREATE DATABASE task_management;
```

2. Update `config.yaml` with your database credentials.

3. Run the API server:
```bash
go run ./cmd/api
```

4. In a separate terminal, run the background worker:
```bash
go run ./cmd/worker
```

### Using Docker

1. Build the images:
```bash
docker build -t task-management-api .
docker build --target production-worker -t task-management-worker .
```

2. Run with Docker Compose (recommended):
```yaml
version: '3.8'
services:
  postgres:
    image: postgres:14-alpine
    environment:
      POSTGRES_DB: task_management
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  api:
    build: .
    target: production-api
    ports:
      - "8080:8080"
    environment:
      - DATABASE_HOST=postgres
      - DATABASE_PASSWORD=postgres
    depends_on:
      - postgres

  worker:
    build: .
    target: production-worker
    environment:
      - DATABASE_HOST=postgres
      - DATABASE_PASSWORD=postgres
    depends_on:
      - postgres

volumes:
  postgres_data:
```

### Running Tests

```bash
go test ./... -v
```

## Authentication Flow

1. **Register**: `POST /api/v1/auth/register` with email and password
2. **Login**: `POST /api/v1/auth/login` with email and password
3. **Get Token**: Receive JWT token in response
4. **Use Token**: Include `Authorization: Bearer <token>` header in requests

## Authorization Rules

- **Regular Users**: Can only access their own tasks
- **Admin Users**: Can access all tasks across all users

## Background Worker

The background worker automatically marks tasks as completed after a configurable delay (default: 5 minutes). Features:

- **Non-blocking**: Uses goroutines and channels for background processing
- **Thread-safe**: Proper synchronization for shared resources
- **Configurable**: Delay can be set via `config.yaml`
- **Idempotent**: Won't double-complete already completed tasks

## Error Handling

All errors return consistent JSON responses:

```json
{
  "error": "error message",
  "details": "optional detailed error info"
}
```

Common HTTP status codes:
- `400` - Bad Request (validation errors)
- `401` - Unauthorized (missing/invalid token)
- `403` - Forbidden (insufficient permissions)
- `404` - Not Found (resource doesn't exist)
- `500` - Internal Server Error

## Technology Stack

- **Framework**: Gin (HTTP web framework)
- **ORM**: GORM (PostgreSQL)
- **Authentication**: JWT (golang-jwt)
- **Validation**: Go Validator
- **Testing**: Testify
- **Database**: PostgreSQL
- **Container**: Docker

## License

MIT License
