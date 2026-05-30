# Go PostgreSQL API

A simple, production-ready Go API with PostgreSQL database following Go best practices.

## Features

- ✅ Health check endpoint
- ✅ RESTful GET endpoints
- ✅ PostgreSQL integration with connection pooling
- ✅ Proper error handling
- ✅ Environment configuration
- ✅ Database seeding with sample data
- ✅ Clean project structure

## Project Structure

```
.
├── main.go              # Application entry point
├── go.mod              # Go module definition
├── .env                # Environment variables (create from .env.example)
├── handlers/           # HTTP request handlers
│   └── handlers.go
├── models/            # Data structures
│   └── models.go
└── database/          # Database connection and operations
    ├── database.go
    └── seed.go
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+ installed and running locally

## Setup Instructions

### 1. Setup PostgreSQL Database

Create a database named `myapp`:

```bash
psql -U postgres -c "CREATE DATABASE myapp;"
```

Or if you're on Windows with PostgreSQL installed:

```bash
psql -U postgres
CREATE DATABASE myapp;
\q
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment (Optional)

The app uses sensible defaults. If your PostgreSQL differs, edit `.env`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=myapp
PORT=8080
```

### 4. Run the Application

```bash
go run main.go
```

The server will start on `http://localhost:8080`. The app will automatically:
- Create the users table
- Seed it with 5 sample users

**Note:** Seeding is idempotent and checks for duplicates before inserting.

## API Endpoints

### Health Check
```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "ok",
  "database": "healthy",
  "time": "2024-01-15T10:30:00Z"
}
```

### Get All Users
```bash
curl http://localhost:8080/users
```

Response:
```json
[]
```

### Get User by ID
```bash
curl http://localhost:8080/users/1
```

## Configuration

The app uses sensible defaults, but you can customize via `.env`:

```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=myapp
```

## Database Schema

The application automatically creates the users table and seeds it on startup:

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Best Practices Implemented

- **Clean Architecture**: Separation of concerns (models, handlers, database)
- **Error Handling**: Proper error logging and HTTP status codes
- **Connection Pooling**: Configured connection pool settings
- **Environment Configuration**: 12-factor app principles
- **Health Checks**: Endpoint to verify API and database health
- **Logging**: Structured logging for debugging
- **Database Safety**: Prepared statements to prevent SQL injection
- **Idempotent Seeding**: Safe to run multiple times without duplicates

## Building for Production

```bash
go build -o app
./app
```

## License

MIT
