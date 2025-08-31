#!/bin/bash

# Kong Gateway Startup Script

echo "🚀 Starting Kong Gateway with Custom Go Plugin..."

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

docker ps | grep kong-gateway > /dev/null
if [ $? -eq 0 ]; then
    docker-compose down
fi

make clean
make install
make build
# Make the plugin executable
chmod +x ./myplugin

# Start Kong Gateway stack
echo "🐳 Starting Kong Gateway stack..."
docker-compose up -d

# Wait for Kong to be healthy
echo "⏳ Waiting for Kong Gateway to be ready..."
timeout=60
counter=0

while [ $counter -lt $timeout ]; do
    if curl -s http://localhost:8001/status > /dev/null 2>&1; then
        echo "✅ Kong Gateway is ready!"
        break
    fi
    echo "   Waiting... ($counter/$timeout)"
    sleep 2
    counter=$((counter + 2))
done

if [ $counter -ge $timeout ]; then
    echo "❌ Kong Gateway failed to start within $timeout seconds"
    echo "📋 Checking container logs..."
    docker-compose logs kong
    exit 1
fi

# Display status
echo ""
echo "🎉 Kong Gateway is running!"
echo "📊 Admin API: http://localhost:8001"
echo "🌐 Proxy API: http://localhost:8000"
echo ""
echo "📋 Quick commands:"
echo "  - Check status: curl http://localhost:8001/status"
echo "  - View logs: docker-compose logs -f kong"
echo "  - Stop: docker-compose down"
echo ""
