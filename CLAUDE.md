# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Chirpy is a Go-based web server that provides a simple social media platform for posting short messages called "chirps". It's built as an HTTP REST API with PostgreSQL database integration and serves static files.

## Architecture

### Core Components
- **main.go**: Entry point with HTTP server setup, route definitions, and middleware
- **apiConfig**: Central configuration struct containing atomic hit counter and database queries
- **Handler Functions**: Separate files for different endpoint handlers (users.go, validate_chirpy.go, metrics.go, reset.go, readiness.go)
- **Database Layer**: Uses sqlc-generated code in `internal/database/` for type-safe SQL operations
- **Static File Server**: Serves files from project root under `/app/` path with hit tracking

### Database Architecture
- **PostgreSQL** backend with connection via `lib/pq` driver
- **sqlc** for generating type-safe Go code from SQL queries
- **goose** for database migrations (schema files in `sql/schema/`)
- **Schema**: Single `users` table with UUID primary key, timestamps, and unique email
- **Queries**: Located in `sql/queries/` with sqlc annotations

### API Endpoints
- `GET /api/healthz`: Health check endpoint
- `GET /admin/metrics`: HTML page showing file server hit count
- `POST /admin/reset`: Reset metrics counter
- `POST /api/validate_chirp`: Validate and clean chirp content (140 char limit, profanity filter)
- `POST /api/users`: Create new user with email, returns user object with UUID, timestamps
- `/app/*`: Static file server with hit counting middleware

## Development Commands

### Database Operations
```bash
# Generate database code from SQL files
sqlc generate

# Run database migrations
goose -dir sql/schema postgres $DB_URL up

# Rollback migration
goose -dir sql/schema postgres $DB_URL down
```

### Building and Running
```bash
# Build the application
go build -o chirpy_2

# Run the server (requires .env file with DB_URL)
./chirpy_2

# Run with go run
go run .
```

### Environment Setup
- Requires `.env` file with `DB_URL` variable for PostgreSQL connection
- Server runs on port 8080 by default
- Uses `github.com/joho/godotenv` for environment variable loading

## Key Patterns

### Error Handling
- `respondWithError()` and `respondWithJSON()` utility functions in json.go for consistent HTTP responses
- Logs 5XX errors and handles JSON marshaling errors gracefully

### Database Integration
- sqlc configuration in `sqlc.yaml` generates Go code in `internal/database/`
- Database queries use prepared statements via generated `*Queries` struct
- Connection established once in main() and passed through apiConfig

### Middleware Pattern
- `middlewareMetricsInc()` wraps file server to track hits using atomic.Int32
- Demonstrates http.Handler composition for cross-cutting concerns

### Request Processing
- JSON request/response pattern with struct-based parameter parsing
- Input validation (chirp length, profanity filtering)
- Type-safe database operations via sqlc-generated code
- Handler methods attached to apiConfig struct for database access
- Context.Background() used for database operations