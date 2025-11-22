# ZZave Blog

A modern blog application built with Go and HTMX, featuring clean architecture, structured logging, and RESTful API design.

## Overview

This blog application follows domain-driven design principles with clean separation of concerns. Built using only Go's standard library for maximum simplicity and performance.

### Features

- **Clean Architecture**: Domain-driven design with dependency injection
- **Structured Logging**: Zap logger with configurable levels and environments  
- **Configuration Management**: Flag-based config with environment variable fallbacks
- **Test-Driven Development**: Comprehensive test coverage with table-driven tests
- **Standard Build Tools**: Makefile for consistent development workflows

## Quick Start

### Prerequisites

- Go 1.19 or later
- Make (optional, for using Makefile commands)

### Installation

```bash
git clone https://github.com/vezzalinistefano/blog.git
cd blog
make build
```

### Running the Application

```bash
# Using make
make run

# Or directly with go
go run ./cmd/blog

# With custom configuration
./bin/blog --port=3000 --log-level=debug --environment=development
```

The server will start on `localhost:8080` by default.

## Configuration

The application supports configuration via command-line flags with environment variable fallbacks.

### Available Configurations

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--port` | `PORT` | `8080` | Server port |
| `--host` | `HOST` | `localhost` | Server host |
| `--storage-path` | `STORAGE_PATH` | `./storage` | Path for local storage |
| `--cache-ttl` | `CACHE_TTL` | `300` | Cache TTL in seconds |
| `--log-level` | `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `--environment` | `ENVIRONMENT` | `production` | Environment (development, production) |

### Configuration Examples

```bash
# Development setup with debug logging
./bin/blog --environment=development --log-level=debug --port=3000

# Production setup via environment variables
export PORT=8080
export LOG_LEVEL=warn
export ENVIRONMENT=production
./bin/blog

# Custom storage location
./bin/blog --storage-path=/var/blog/data --cache-ttl=600
```

## API Endpoints

### Health Check

**GET** `/health`

Returns application health status.

```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "ok"
}
```

### Home Page

**GET** `/`

Returns the blog home page.

```bash
curl http://localhost:8080/
```

**Response:**
```html
<!DOCTYPE html>
<html>
<head>
    <title>ZZave Blog</title>
</head>
<body>
    <h1>Welcome to ZZave Blog</h1>
    <p>A blog powered by Go and HTMX</p>
</body>
</html>
```

## Development

### Project Structure

```
.
├── cmd/blog/           # Application entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── handler/        # HTTP handlers
│   ├── logger/         # Logging interface and implementation
│   └── server/         # Server setup and routing
├── pkg/               # Public libraries (when needed)
├── Makefile          # Development commands
└── README.md
```

### Available Commands

```bash
# Format, lint, test, and build
make all

# Format code
make fmt

# Run linter
make lint  

# Run tests
make test

# Build binary
make build

# Run application
make run

# Development mode (build and run)
make dev

# Clean build artifacts
make clean

# Show help
make help
```

### Testing

```bash
# Run all tests
go test ./...

# Run tests with race detection
go test -race ./...

# Run tests with coverage
go test -cover ./...

# Using make
make test
```

### Code Quality

The project follows Go best practices:

- **Formatting**: All code is formatted with `gofmt` and `goimports`
- **Linting**: Uses `go vet` for static analysis
- **Testing**: Table-driven tests with comprehensive coverage
- **Error Handling**: Proper error wrapping and structured error messages
- **Logging**: Structured logging with contextual information

### Architecture Principles

- **Domain-Driven Design**: Code organized by business domain, not technical layers
- **Dependency Injection**: Dependencies injected via constructors in main.go
- **Interface Segregation**: Small, focused interfaces (1-3 methods)
- **Accept Interfaces, Return Structs**: Clean API boundaries
- **Test-Driven Development**: Tests written before implementation

## Deployment

### Environment Variables

For production deployment, set these environment variables:

```bash
export PORT=8080
export HOST=0.0.0.0
export LOG_LEVEL=info
export ENVIRONMENT=production
export STORAGE_PATH=/app/storage
export CACHE_TTL=600
```

### Docker (Future Enhancement)

The application is designed to be easily containerized when needed.

## Contributing

1. Follow the existing code style and patterns
2. Write tests for new functionality (TDD approach)
3. Ensure all tests pass: `make test`
4. Format code: `make fmt`
5. Run linter: `make lint`

## License

This project is licensed under the MIT License.

## Roadmap

- [ ] Blog post management (CRUD operations)
- [ ] Markdown parsing and rendering
- [ ] In-memory caching implementation
- [ ] Storage backend abstraction (S3, GCS support)
- [ ] HTMX frontend components
- [ ] Authentication system
- [ ] Admin dashboard