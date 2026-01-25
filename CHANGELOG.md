# Changelog

All notable changes to this project are documented in this file.

## 2026-01-25

### Added
- **CLI Tool** (`cmd/cli/`) - Interactive TUI for task creation using Bubble Tea framework
  - Task type selector (Email/Report/Process)
  - Type-specific forms for each task type
  - Confirmation step before submission
- **Logger Package** (`internal/logger/`) - Structured logging with zerolog
- **Dependencies** - Added Bubble Tea TUI framework packages

### Changed
- **Server Main** (`cmd/server/main.go`) - Integrated logger initialization
- **Worker Pool** (`internal/worker/pool.go`) - Improved task distribution logic
- **Worker** (`internal/worker/worker.go`) - Enhanced task processing
- **Config** (`config/config.go`) - Minor configuration updates
- **README** (`README.md`) - Added CLI tool documentation, updated architecture diagram, added Form interface, updated Go version requirement to 1.25+

---

## 2026-01-19

### Added
- **Worker System** (`internal/worker/`)
  - `worker.go` - Individual worker implementation with task processing
  - `pool.go` - Worker pool management with polling mechanism
  - Retry logic with exponential backoff (up to 3 retries)
  - Task type handlers: email, report, process
- **Server Entry Point** (`cmd/server/main.go`)
  - Application lifecycle management
  - Graceful shutdown with signal handling (SIGINT/SIGTERM)
  - HTTP server with configurable timeouts
- **Documentation** (`README.md`) - Project overview and setup instructions
- **Environment Example** (`.env.example`) - Sample configuration

### Changed
- **API Handler** (`internal/api/handler.go`) - Minor improvements
- **Database Queries** (`internal/db/queries.go`) - Added retry support queries
- **Task Model** (`internal/models/task.go`) - Simplified structure

---

## 2026-01-18

### Added
- **Project Initialization**
  - Go module setup (go 1.25.6)
  - Dependencies: pq, zerolog, godotenv, uuid
- **Configuration System** (`config/config.go`)
  - Environment variable loading with defaults
  - Server, Worker, and Database configuration structs
- **Database Layer** (`internal/db/`)
  - `db.go` - PostgreSQL connection pool management
  - `queries.go` - CRUD operations for tasks
- **Data Models** (`internal/models/task.go`)
  - Task struct with status enum (PENDING, PROCESSING, FINISHED, RETRY, FAILED)
  - JSON/DB struct tags
- **Database Migration** (`migrations/001_create_tasks_table.sql`)
  - Task table with JSONB data storage
  - Performance indexes for status, created_at, scheduled_for, next_retry_at
- **API Layer** (`internal/api/`)
  - `handler.go` - HTTP request handlers with validation
  - `routes.go` - Route configuration (POST /tasks, GET /tasks/{id}, GET /tasks/pending)
