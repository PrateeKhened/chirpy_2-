# Chirpy

A Go-based web server that provides a simple social media platform for posting short messages called "chirps". Built as an HTTP REST API with PostgreSQL database integration and static file serving capabilities.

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
   # Create .env file
   echo "DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable" > .env
   ```

3. **Database setup**
   ```bash
   # Run migrations
   goose -dir sql/schema postgres $DB_URL up
   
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

### Endpoints

#### Health Check
```http
GET /api/healthz
```
Returns server health status.

**Response:**
```
200 OK
```

#### Create User
```http
POST /api/users
Content-Type: application/json

{
  "email": "user@example.com"
}
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2025-09-06T09:27:12.829045Z",
  "updated_at": "2025-09-06T09:27:12.829045Z",
  "email": "user@example.com"
}
```

#### Validate Chirp
```http
POST /api/validate_chirp
Content-Type: application/json

{
  "body": "This is my first chirp with some kerfuffle!"
}
```

**Response:**
```json
{
  "cleaned_body": "This is my first chirp with some ****!"
}
```

**Validation Rules:**
- Maximum 140 characters
- Profanity filtering (replaces: kerfuffle, sharbert, fornax)

#### Admin Endpoints

**View Metrics**
```http
GET /admin/metrics
```
Returns HTML page showing file server hit count.

**Reset Metrics**
```http
POST /admin/reset
```
Resets the hit counter to zero.

### Static Files
- **Path**: `/app/*`
- **Source**: Project root directory
- **Features**: Automatic hit counting via middleware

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
# Test user creation
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"email": "test@chirpy.com"}'

# Test chirp validation
curl -X POST http://localhost:8080/api/validate_chirp \
  -H "Content-Type: application/json" \
  -d '{"body": "Hello chirpy world!"}'

# Check server health
curl http://localhost:8080/api/healthz
```

## Dependencies

- **Database**: `github.com/lib/pq` - PostgreSQL driver
- **Environment**: `github.com/joho/godotenv` - Environment variable loading
- **UUID**: `github.com/google/uuid` - UUID generation
- **Code Generation**: `sqlc` - Type-safe SQL code generation
- **Migrations**: `goose` - Database schema migrations

## License

This project is part of a learning exercise for building Go web applications.