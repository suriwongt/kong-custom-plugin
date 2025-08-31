# pkg Package

The `pkg` directory contains public library code that can be imported and used by external applications. This follows Go project layout best practices.

## Packages

### `/pkg/cli`
Command-line interface utilities for the Kong plugin.

**Features:**
- `-dump` flag handling for plugin metadata output
- JSON marshaling of plugin information

**Usage:**
```go
import "kong-custom-plugin/pkg/cli"

if cli.HandleDumpFlag() {
    return // Plugin info was dumped, exit
}
```

### `/pkg/logger`
Structured logging utilities with different log levels.

**Features:**
- Info, Error, Debug, Fatal logging levels
- Formatted logging with prefixes
- Debug logging controlled by DEBUG environment variable

**Usage:**
```go
import "kong-custom-plugin/pkg/logger"

log := logger.New("myplugin")
log.Info("Plugin started")
log.Errorf("Error occurred: %v", err)
```

### `/pkg/validator`
Input validation utilities for Kong plugin configuration.

**Features:**
- Message content validation
- URL format validation
- HTTP status code validation
- Hostname validation

**Usage:**
```go
import "kong-custom-plugin/pkg/validator"

v := validator.New()
if err := v.ValidateMessage(message); err != nil {
    return err
}
```

### `/pkg/utils`
Common utility functions for string manipulation and HTTP operations.

**Features:**
- String sanitization and formatting
- HTTP header formatting
- Timestamp generation
- HTTP method validation
- URL host extraction

**Usage:**
```go
import "kong-custom-plugin/pkg/utils"

u := utils.New()
clean := u.SanitizeString(userInput)
header := u.FormatHeader("x-custom", "value")
```

## Design Principles

1. **Public API**: All packages in `pkg/` are designed to be importable by external applications
2. **No Internal Dependencies**: Packages should not depend on `internal/` packages
3. **Self-Contained**: Each package should be independently usable
4. **Well-Documented**: Clear interfaces and usage examples
5. **Testable**: Designed for easy unit testing

## Import Path

All packages use the module import path:
```go
import "kong-custom-plugin/pkg/[package-name]"
```
