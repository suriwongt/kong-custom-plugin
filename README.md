# Kong Custom Plugin in Go

A custom Kong plugin written in Go that demonstrates request/response processing, header manipulation, and request blocking capabilities.

## Features

- **Request Logging**: Logs incoming requests with method, host, and path
- **Header Manipulation**: Adds custom headers to requests and responses
- **Request Blocking**: Can block requests based on configuration
- **Response Processing**: Processes and logs response status codes
- **Docker Support**: Complete Docker Compose setup for development and testing

## Quick Start with Docker

The fastest way to get started is using Docker Compose:

```bash
# Start Kong Gateway with PostgreSQL
make docker-up

# Check Kong status
curl http://localhost:8001/status

# Test the setup
curl http://localhost:8000/test
```

## Configuration

The plugin accepts the following configuration parameters:

- `message` (string, default: "Hello from Go plugin"): Custom message added to response headers
- `status` (integer, default: 200): HTTP status code for custom responses (100-599)

## Docker Setup

### Services Included

- **Kong Gateway** (port 8000 proxy, 8001 admin)
- **Declarative Configuration** (no database required)

### Docker Commands

```bash
# Start Kong Gateway stack
make docker-up

# Stop Kong Gateway
make docker-down

# View Kong logs
make docker-logs

# Check Kong status
make docker-status

# Test the plugin
make test-plugin
```

### Manual Docker Commands

```bash
# Start services
docker-compose up -d

# Check logs
docker-compose logs kong

# Stop services
docker-compose down
```

## Building the Plugin

### Prerequisites

- Go 1.21 or later
- Docker and Docker Compose (for containerized setup)

### Build Commands

```bash
# Install dependencies
make install

# Build the plugin (macOS)
make build

# Build for Linux (required for Docker)
make build-linux

# Build for all platforms
make build-all

# Clean build artifacts
make clean
```

## Kong Gateway URLs

Once running, Kong Gateway provides these endpoints:

- **Proxy API**: http://localhost:8000
- **Admin API**: http://localhost:8001
- **Proxy SSL**: https://localhost:8443
- **Admin SSL**: https://localhost:8444

## Testing the Setup

### Create a Test Service

```bash
# Create service
curl -X POST http://localhost:8001/services \
  --data "name=test-service" \
  --data "url=http://httpbin.org/anything"

# Create route
curl -X POST http://localhost:8001/services/test-service/routes \
  --data "paths[]=/test"

# Test the route
curl http://localhost:8000/test
```

### Plugin Usage Examples

**Note**: The custom Go plugin requires additional configuration to load properly in Kong. The current setup provides a working Kong Gateway for testing standard functionality.

```bash
# Add plugin to a service (when plugin is properly configured)
curl -X POST http://localhost:8001/services/test-service/plugins \
  --data "name=custom-go-plugin" \
  --data "config.message=Hello World"

# Global plugin
curl -X POST http://localhost:8001/plugins \
  --data "name=custom-go-plugin" \
  --data "config.message=Global processing"
```

## Plugin Behavior

### Access Phase
- Logs incoming request details (method, host, path)
- Adds `X-Custom-Plugin: processed` header to service request
- Blocks requests if `message` is set to "block" (returns 403)

### Response Phase
- Adds `X-Custom-Response` header with configured message
- Logs response status code

## Development

### Project Structure (Go Best Practices)
```
.
├── cmd/
│   └── myplugin/
│       └── main.go          # Plugin binary entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration and metadata
│   └── plugin/
│       └── plugin.go        # Core plugin logic
├── pkg/
│   └── utils.go             # Utility functions
├── main.go                  # Legacy entry point (deprecated)
├── schema.lua               # Kong plugin schema definition
├── go.mod                   # Go module definition
├── docker-compose.yml       # Docker Compose configuration
├── kong.yml                 # Kong declarative configuration
├── .env                     # Environment variables
├── start-kong.sh           # Kong startup script
├── test-plugin.sh          # Plugin testing script
├── Makefile                # Build automation
└── README.md               # This file
```

#### Go Project Structure Explained

**`/cmd` Directory**
- Contains main applications for the project
- Each subdirectory is an executable
- `cmd/myplugin/main.go` - Main plugin binary

**`/internal` Directory**  
- Private application and library code
- Not importable by other applications
- `internal/plugin/` - Core plugin implementation
- `internal/config/` - Configuration management

**`/pkg` Directory**
- Library code that can be used by external applications
- Public API of your library
- `pkg/utils.go` - Shared utility functions

### Environment Variables

The `.env` file contains configuration for:
- Kong declarative mode settings
- Port configurations

### Development Workflow

1. **Build the plugin**: `make build-linux`
2. **Start Kong**: `make docker-up`
3. **Test changes**: `make test-plugin`
4. **View logs**: `make docker-logs`
5. **Stop services**: `make docker-down`

## Plugin Priority

The plugin runs with priority `1000`, which means it executes before most standard Kong plugins but after authentication plugins.

## Troubleshooting

### Common Issues

1. **Kong not starting**: Check `docker-compose logs kong` for errors
2. **Port conflicts**: Ensure ports 8000, 8001 are available
3. **Plugin not loading**: Verify the Linux binary is built correctly
4. **Configuration errors**: Check `kong.yml` syntax and formatting

### Useful Commands

```bash
# Check container status
docker-compose ps

# Restart specific service
docker-compose restart kong

# View all logs
docker-compose logs

# Clean up everything
docker-compose down -v
```

## Next Steps

To fully integrate the custom Go plugin:

1. Configure Kong's plugin server settings
2. Set up proper plugin loading mechanisms
3. Test plugin functionality with real requests
4. Add comprehensive error handling

## License

This is a demonstration plugin for educational purposes.
