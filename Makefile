.PHONY: build clean install test

# Plugin name
PLUGIN_NAME = myplugin


# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(PLUGIN_NAME)
	go clean

# Install dependencies
install:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Test the plugin
test:
	@echo "Running tests..."
	go test -v ./...

# Build the plugin
build:
	@echo "Building Kong Go plugin..."
	go mod tidy
	GOOS=linux GOARCH=amd64 go build -o $(PLUGIN_NAME) .
	@echo "Plugin built successfully: $(PLUGIN_NAME)"


# Docker commands
docker-up: build
	@echo "Starting Kong Gateway with custom plugin..."
	chmod +x start-kong.sh test-plugin.sh
	./start-kong.sh

docker-down:
	@echo "Stopping Kong Gateway..."
	docker-compose down

docker-logs:
	@echo "Showing Kong logs..."
	docker-compose logs -f kong

docker-status:
	@echo "Checking Kong status..."
	curl -s http://localhost:8001/status || echo "Kong not responding"

# Test the plugin
test-plugin: 
	@echo "Testing custom plugin..."
	chmod +x test-plugin.sh
	./test-plugin.sh
