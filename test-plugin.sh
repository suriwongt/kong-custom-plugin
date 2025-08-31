#!/bin/bash

# Test script for Kong Custom Go Plugin

echo "🧪 Testing Kong Custom Go Plugin..."

# Check if Kong is running
if ! curl -s http://localhost:8001/status > /dev/null; then
    echo "❌ Kong is not running. Start it with: ./start-kong.sh"
    exit 1
fi

echo "✅ Kong is running"

# Create a test service
echo "📝 Creating test service..."
SERVICE_RESPONSE=$(curl -s -X POST http://localhost:8001/services \
  --data "name=test-service" \
  --data "url=http://httpbin.org/anything")

if echo "$SERVICE_RESPONSE" | grep -q "test-service"; then
    echo "✅ Test service created"
else
    echo "ℹ️  Service might already exist, continuing..."
fi

# Create a route for the service
echo "📝 Creating test route..."
ROUTE_RESPONSE=$(curl -s -X POST http://localhost:8001/services/test-service/routes \
  --data "paths[]=/test")

if echo "$ROUTE_RESPONSE" | grep -q "/test"; then
    echo "✅ Test route created"
else
    echo "ℹ️  Route might already exist, continuing..."
fi

# Add the custom plugin to the service
echo "🔌 Adding custom Go plugin to service..."
PLUGIN_RESPONSE=$(curl -s -X POST http://localhost:8001/services/test-service/plugins \
  --data "name=custom-go-plugin" \
  --data "config.message=Hello from Docker Kong" \
  --data "config.status=200")

if echo "$PLUGIN_RESPONSE" | grep -q "custom-go-plugin"; then
    echo "✅ Custom plugin added successfully"
else
    echo "❌ Failed to add custom plugin"
    echo "Response: $PLUGIN_RESPONSE"
    exit 1
fi

# Test the plugin with a request
echo "🌐 Testing plugin with HTTP request..."
sleep 2  # Give Kong a moment to configure

TEST_RESPONSE=$(curl -s -i http://localhost:8000/test)
echo "📋 Response headers:"
echo "$TEST_RESPONSE" | head -20

if echo "$TEST_RESPONSE" | grep -q "X-Custom-Response: Hello from Docker Kong"; then
    echo "✅ Plugin is working! Custom header found."
else
    echo "⚠️  Custom header not found in response"
fi

# Test blocking functionality
echo "🚫 Testing request blocking..."
curl -s -X PATCH http://localhost:8001/services/test-service/plugins/custom-go-plugin \
  --data "config.message=block" > /dev/null

sleep 1
BLOCK_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8000/test)

if [ "$BLOCK_RESPONSE" = "403" ]; then
    echo "✅ Request blocking works! Got 403 status"
else
    echo "⚠️  Expected 403, got $BLOCK_RESPONSE"
fi

# Reset plugin config
echo "🔄 Resetting plugin configuration..."
curl -s -X PATCH http://localhost:8001/services/test-service/plugins/custom-go-plugin \
  --data "config.message=Test completed" > /dev/null

echo ""
echo "🎉 Plugin testing completed!"
echo "📊 Check Kong logs: docker-compose logs kong"
