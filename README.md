# Task Queue System - Go Learning Project

A distributed task queue system built in Go to learn fundamental and advanced Go concepts through practical implementation.

## What This Project Does

An HTTP API that accepts tasks, stores them in PostgreSQL, and processes them asynchronously using a pool of worker goroutines. Tasks can be scheduled, retried on failure with exponential backoff, and tracked throughout their lifecycle.

## Architecture

```
HTTP API  → PostgreSQL Database ← Worker Pool
CLI Tool  ↗
```

- API receives task creation requests
- CLI provides interactive terminal UI for task creation
- Tasks stored in PostgreSQL with status tracking
- Worker pool continuously polls for pending tasks
- Workers process tasks concurrently and update status

## Go Concepts Covered

### Core Concepts
- **Structs and Types**: Custom types, struct tags, field composition
- **Pointers**: Pointer receivers, passing by reference, value vs pointer semantics
- **Interfaces**: Definition, implicit implementation, polymorphism
- **Error Handling**: Multiple return values, error wrapping, early returns

### Concurrency
- **Goroutines**: Background task processing, concurrent workers
- **Channels**: Buffered/unbuffered channels, sending/receiving, signaling
- **Select Statement**: Multiplexing channel operations, non-blocking operations
- **Sync Primitives**: WaitGroups for coordinating goroutines

### Advanced
- **Context**: Timeouts, cancellation, request-scoped values
- **JSON**: Marshaling/unmarshaling, working with RawMessage
- **Database**: Connection pooling, prepared statements, scanning rows
- **Graceful Shutdown**: Signal handling, cleanup, coordinated shutdown

### Project Organization
- **Package Structure**: internal packages, separation of concerns
- **Method Receivers**: Organizing behavior around types
- **Defer**: Resource cleanup, ensuring execution order

## Key Files to Study

| File | Focus Area |
|------|------------|
| [internal/models/task.go](internal/models/task.go) | Structs, types, tags |
| [internal/db/queries.go](internal/db/queries.go) | Database operations, pointers, errors |
| [internal/api/handler.go](internal/api/handler.go) | HTTP handlers, interfaces, methods |
| [internal/worker/worker.go](internal/worker/worker.go) | Goroutines, channels, concurrency |
| [internal/worker/pool.go](internal/worker/pool.go) | Worker pool pattern, sync primitives |
| [cmd/server/main.go](cmd/server/main.go) | Application lifecycle, graceful shutdown |
| [cmd/cli/main.go](cmd/cli/main.go) | TUI patterns, Bubble Tea framework |
| [internal/logger/logger.go](internal/logger/logger.go) | Structured logging setup |

## API Endpoints

**Create Task**
```bash
POST /tasks
{
  "type": "email",
  "description": "Send welcome email",
  "data": { "to": "user@example.com", "subject": "Welcome!" },
  "scheduled_for": "2026-01-20T10:00:00Z"  // optional
}
```

**Get Task**
```bash
GET /tasks/{id}
```

**Get Pending Tasks**
```bash
GET /tasks/pending?limit=10
```

## CLI Tool

Interactive terminal UI for creating tasks:

```bash
go run cmd/cli/main.go
```

**Workflow:**
1. Select task type (Email/Report/Process)
2. Fill in task-specific form fields
3. Review and confirm submission

**Controls:**
- Arrow keys: Navigate options
- Enter: Select/Submit
- q/Ctrl+C: Quit

## Task Types Supported

- `email`: Send email (simulated)
- `report`: Generate report (simulated)
- `process`: Process data (simulated)

## Database Schema

PostgreSQL with custom enum and JSONB:
- Task status enum: PENDING, PROCESSING, FINISHED, RETRY, FAILED
- JSONB columns for flexible task data and metadata
- Automatic retry with exponential backoff (up to 3 attempts)

## Setup

### Prerequisites
- Go 1.25+
- PostgreSQL 14+

### Environment Variables
```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=go-db
WORKER_POOL_SIZE=5
WORKER_POLL_INTERVAL=5
```

### Run
```bash
# Run migrations
psql -U postgres -d go-db -f migrations/001_create_tasks_table.sql

# Start server
go run cmd/server/main.go
```

## Learning Path

1. Start with [internal/models/task.go](internal/models/task.go) - understand structs and types
2. Study [internal/db/queries.go](internal/db/queries.go) - see pointers and error handling in action
3. Review [internal/api/handler.go](internal/api/handler.go) - learn HTTP handlers and methods
4. Deep dive into [internal/worker/](internal/worker/) - master goroutines, channels, and concurrency
5. Understand [cmd/server/main.go](cmd/server/main.go) - application lifecycle and shutdown
6. Explore [cmd/cli/](cmd/cli/) - learn TUI patterns with Bubble Tea framework

## Interfaces Defined

The project includes custom interfaces demonstrating Go's interface system:

- **TaskWorker**: Defines Start/Stop methods - implemented by Worker ([internal/worker/worker.go](internal/worker/worker.go#L15-L20))
- **WorkerPool**: Defines Start/Stop methods - implemented by Pool ([internal/worker/pool.go](internal/worker/pool.go#L14-L19))
- **TaskHandler**: Defines HTTP handler methods - implemented by Handler ([internal/api/handler.go](internal/api/handler.go#L16-L22))
- **Form**: Defines TUI form methods - implemented by EmailForm, ReportForm, ProcessForm ([cmd/cli/components/form.go](cmd/cli/components/form.go))

**Key Learning**: Go interfaces are satisfied implicitly. If a type has the required methods, it automatically implements the interface without explicit declaration.

## Common Go Patterns Used

- Interface definition and implicit implementation
- Constructor functions: `NewHandler()`, `NewWorker()`, `NewPool()`
- Error wrapping with `fmt.Errorf()` and `%w`
- Defer for resource cleanup
- Early returns for error cases
- Channels for inter-goroutine communication
- Context propagation for timeouts
