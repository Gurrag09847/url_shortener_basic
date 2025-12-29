# URL Shortening Service

A simple and efficient URL shortening service built with Go. This project is part of the [roadmap.sh URL Shortening Service project](https://roadmap.sh/projects/url-shortening-service).

## Features

- Create shortened URLs with auto-generated 8-character codes
- Retrieve original URLs by short code
- Update existing shortened URLs
- Delete shortened URLs
- Track URL access statistics
- RESTful API design
- Automatic database initialization
- Request logging middleware

## Tech Stack

- **Language:** Go
- **Database:** SQLite
- **HTTP Router:** Standard library (`net/http`)

## Prerequisites

- Go 1.21 or higher

## Installation

1. Clone the repository:
```bash
git clone https://github.com/Gurrag09847/url_short.git
cd url_short
```

2. Install dependencies:
```bash
go mod download
```

## Running the Application

### Quick Start
```bash
# Run directly - no configuration needed!
go run cmd/api/main.go
```

The database will be created automatically on first run.

### Build and Run
```bash
# Build the binary
go build -o url-shortener cmd/api/main.go

# Run the binary
./url-shortener
```

## Configuration

The application uses `godotenv/autoload` to automatically load environment variables from a `.env` file if one exists. However, the application will work with default values if no `.env` file is present.

**Optional:** Create a `.env` file in the root directory to customize configuration:
```env
# Example - adjust based on your needs
PORT=8080
DB_PATH=./urls.db
```

> **Note:** Check your server configuration for the actual port being used.

## API Endpoints

### Health Check
```bash
GET /hello

# Response: 200 OK
Hello World
```

### Create Short URL
```bash
POST /shorten
Content-Type: application/json

{
  "url": "https://example.com/very/long/url"
}

# Response: 201 Created
{
  "id": 1,
  "url": "https://example.com/very/long/url",
  "short_code": "abc12345",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Get Original URL
```bash
GET /shorten/{short_code}

# Response: 200 OK
{
  "id": 1,
  "url": "https://example.com/very/long/url",
  "short_code": "abc12345",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Update Short URL
```bash
PUT /shorten/{short_code}
Content-Type: application/json

{
  "url": "https://example.com/updated/url"
}

# Response: 200 OK
{
  "id": 1,
  "url": "https://example.com/updated/url",
  "short_code": "abc12345",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:01Z"
}
```

### Delete Short URL
```bash
DELETE /shorten/{short_code}

# Response: 204 No Content
```

### Get URL Statistics
```bash
GET /shorten/{short_code}/stats

# Response: 200 OK
{
  "id": 1,
  "url": "https://example.com/very/long/url",
  "short_code": "abc12345",
  "access_count": 42,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:01Z"
}
```

## Example Usage
```bash
# Test the server
curl http://localhost:8080/hello

# Create a short URL
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://github.com/Gurrag09847/url_short"}'

# Get the original URL (access count increments automatically)
curl http://localhost:8080/shorten/abc12345

# Update a short URL
curl -X PUT http://localhost:8080/shorten/abc12345 \
  -H "Content-Type: application/json" \
  -d '{"url": "https://github.com/updated"}'

# Get statistics
curl http://localhost:8080/shorten/abc12345/stats

# Delete a short URL
curl -X DELETE http://localhost:8080/shorten/abc12345
```

## Project Structure
```
url_short/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point & DB setup
├── internal/
│   ├── database/
│   │   └── database.go          # Database connection
│   ├── server/
│   │   ├── server.go            # HTTP server setup
│   │   └── routes.go            # Route definitions & middleware
│   ├── shortener/
│   │   ├── handler.go           # HTTP handlers
│   │   ├── service.go           # Business logic
│   │   └── models.go            # Data models
│   └── pkg/
│       ├── generator/           # Short code generator
│       ├── httpx/               # HTTP utilities
│       └── url/                 # URL validation
├── .env                         # Environment variables (optional)
├── go.mod
├── go.sum
└── README.md
```

## Database Schema

The application automatically creates the following table on startup:
```sql
CREATE TABLE IF NOT EXISTS urls (
  id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
  url TEXT NULL,
  short_code VARCHAR(8) NOT NULL UNIQUE,
  access_count INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

## Features Details

- **Automatic Short Code Generation:** 8-character unique codes are generated automatically
- **Access Tracking:** Each time a URL is retrieved, the access count increments
- **Collision Handling:** The service retries if a generated code already exists
- **Input Validation:** URLs are validated before being stored
- **RESTful Design:** Standard HTTP methods and status codes
- **Request Logging:** All requests are logged with method and path

## Error Responses

The API returns consistent error responses:
```json
{
  "message": "error description here"
}
```

Common status codes:
- `400 Bad Request` - Invalid input or malformed request
- `404 Not Found` - Short code doesn't exist
- `500 Internal Server Error` - Server-side error

## Testing
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

## Development

The project uses Go modules for dependency management. Key dependencies:
- `github.com/joho/godotenv` - Environment variable management
- `github.com/gobigbang/binder` - HTTP request binding
- Standard library for HTTP server and SQLite

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Project Link

This project is part of the roadmap.sh backend projects:  
**https://roadmap.sh/projects/url-shortening-service**

## Author

[Gurrag09847](https://github.com/Gurrag09847)
