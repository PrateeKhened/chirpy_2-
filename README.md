# Chirpy 🐦

A lightweight Go-based social media platform for posting short messages called "chirps". Built as a REST API with PostgreSQL database integration, featuring user management, content validation, and static file serving with metrics tracking.

## Features

- 🐦 **Chirp Validation**: Post validation with 140 character limit and profanity filtering
- 👥 **User Management**: Create users with unique email addresses
- 📊 **Metrics Tracking**: Built-in hit counter for file server requests
- 🗄️ **Database Integration**: Type-safe PostgreSQL operations using sqlc
- 🔄 **Database Migrations**: Schema management with goose
- 📁 **Static File Serving**: Serve web assets with request tracking

## Quick Start

### Prerequisites

- Go 1.24.1+
- PostgreSQL database
- [sqlc](https://sqlc.dev/) - `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- [goose](https://github.com/pressly/goose) - `go install github.com/pressly/goose/v3/cmd/goose@latest`

### Setup

1. **Clone and install dependencies**
   ```bash
   git clone <repository-url>
   cd chirpy_2
   go mod download
   ```

2. **Environment configuration**
   ```bash
   # Create .env file with your database credentials
   cat > .env << EOF
DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
EOF
   ```

3. **Database setup**
   ```bash
   # Create database (if it doesn't exist)
   createdb chirpy
   
   # Load environment variables
   source .env
   
   # Run migrations
   goose -dir sql/schema postgres "$DB_URL" up
   
   # Generate database code
   sqlc generate
   ```

4. **Build and run**
   ```bash
   # Build the application
   go build -o chirpy_2
   
   # Start the server
   ./chirpy_2
   ```

The server will start on `http://localhost:8080`

## API Documentation

### API Endpoints

#### Health Check
```http
GET /api/healthz
```
**Description:** Returns server health status.

**Response:**
```http
HTTP/1.1 200 OK
Content-Type: text/plain; charset=utf-8

OK
```

---

#### Create User
```http
POST /api/users
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "user@example.com"
}
```

**Success Response:**
```http
HTTP/1.1 201 Created
Content-Type: application/json

{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2025-09-06T09:27:12.829045Z",
  "updated_at": "2025-09-06T09:27:12.829045Z",
  "email": "user@example.com"
}
```

**Error Response:**
```http
HTTP/1.1 500 Internal Server Error
Content-Type: application/json

{
  "error": "Couldn't create user"
}
```

**Notes:**
- Email must be unique in the database
- UUID is automatically generated
- Timestamps are automatically set to current time

---

#### Validate Chirp
```http
POST /api/validate_chirp
Content-Type: application/json
```

**Request Body:**
```json
{
  "body": "This is my first chirp with some kerfuffle!"
}
```

**Success Response:**
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "cleaned_body": "This is my first chirp with some ****!"
}
```

**Error Responses:**
```http
HTTP/1.1 400 Bad Request
Content-Type: application/json

{
  "error": "Chirp is too long"
}
```

**Validation Rules:**
- **Maximum Length:** 140 characters
- **Profanity Filter:** Replaces prohibited words with `****`
  - Filtered words: `kerfuffle`, `sharbert`, `fornax`
  - Filter is case-insensitive
  - Only replaces complete word matches

---

### Admin Endpoints

#### View Metrics
```http
GET /admin/metrics
```

**Description:** Returns HTML page showing file server hit count.

**Response:**
```http
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8

<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited 42 times!</p>
  </body>
</html>
```

---

#### Reset Metrics
```http
POST /admin/reset
```

**Description:** Resets the file server hit counter to zero and clears database.

**Success Response (Development):**
```http
HTTP/1.1 200 OK
Content-Type: text/plain; charset=utf-8

Reset Successful
```

**Error Response (Production):**
```http
HTTP/1.1 403 Forbidden
Content-Type: application/json

{
  "error": "Forbidden"
}
```

**Notes:**
- Only available when `PLATFORM=dev`
- Resets both file server hit counter and database
- Returns 403 Forbidden in production environments

---

### Static File Server

#### Serve Static Files
```http
GET /app/*
```

**Description:** Serves static files from the project root directory with automatic hit counting.

**Example:**
```http
GET /app/index.html
GET /app/assets/style.css
GET /app/images/logo.png
```

**Features:**
- **Path Mapping:** `/app/filename` → `./filename` (project root)
- **Hit Tracking:** Each request increments the metrics counter
- **Middleware:** Uses `middlewareMetricsInc` for request counting
- **Content Types:** Automatically determined by file extension

**Response:**
- Returns the requested file if it exists
- Returns 404 if file not found
- Includes appropriate `Content-Type` headers

## Architecture

### Project Structure
```
chirpy_2/
├── main.go              # Entry point and route definitions
├── users.go             # User creation handler
├── validate_chirpy.go   # Chirp validation handler
├── metrics.go           # Metrics and hit tracking
├── reset.go             # Admin reset functionality  
├── readiness.go         # Health check handler
├── json.go              # JSON response utilities
├── sql/
│   ├── schema/          # Database migration files
│   └── queries/         # SQL queries for sqlc
├── internal/
│   └── database/        # Generated sqlc code
└── assets/              # Static web assets
```

### Key Components

- **apiConfig**: Central configuration struct containing atomic hit counter and database queries
- **sqlc Integration**: Type-safe database operations with generated Go code
- **Middleware**: Request tracking middleware for file server hits
- **Error Handling**: Consistent JSON error responses with proper HTTP status codes

## Development

### Database Operations
```bash
# Add new migration
goose -dir sql/schema create migration_name sql

# Apply migrations
goose -dir sql/schema postgres $DB_URL up

# Rollback migration
goose -dir sql/schema postgres $DB_URL down

# Regenerate database code after schema changes
sqlc generate
```

### Testing the API
```bash
# Health check
curl http://localhost:8080/api/healthz

# Create a user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"email": "test@chirpy.com"}'

# Validate chirp content
curl -X POST http://localhost:8080/api/validate_chirp \
  -H "Content-Type: application/json" \
  -d '{"body": "This is my first chirp with some kerfuffle!"}'

# View metrics (HTML response)
curl http://localhost:8080/admin/metrics

# Reset metrics counter
curl -X POST http://localhost:8080/admin/reset
```

### Running Tests
```bash
# Run Go tests (if any exist)
go test ./...

# Run with race detection
go run -race .

# Check for common Go issues
go vet ./...
```

## Technology Stack

### Runtime Dependencies
- **Go**: 1.24.1+
- **PostgreSQL**: Database backend
- **Libraries**:
  - `github.com/lib/pq` - PostgreSQL driver
  - `github.com/joho/godotenv` - Environment variable loading
  - `github.com/google/uuid` - UUID generation

### Development Tools
- **[sqlc](https://sqlc.dev/)**: Type-safe SQL code generation
- **[goose](https://github.com/pressly/goose)**: Database schema migrations

### Installation Commands
```bash
# Install development tools
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
```

## Development Notes

### Environment Variables
- `DB_URL`: PostgreSQL connection string (required)
- `PLATFORM`: Environment identifier (optional, defaults to "dev")

### Database Schema
The application uses a single `users` table:
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    email TEXT NOT NULL UNIQUE
);
```

### Error Handling
- Consistent JSON error responses
- Proper HTTP status codes
- 5XX errors are logged server-side
- Client errors (4XX) include descriptive messages

## Contributing

This is a learning project for building Go web applications. Feel free to explore the code structure and patterns used.

### Code Organization
- Handler functions are separated by feature (users.go, metrics.go, etc.)
- Database operations use sqlc-generated type-safe code
- Configuration is centralized in the `apiConfig` struct
- Middleware pattern used for cross-cutting concerns (metrics tracking)