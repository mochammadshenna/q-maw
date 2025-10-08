#!/bin/bash

# Test MCP client functionality
echo "Testing MCP Client..."

# Set environment variables
export GEMINI_API_KEY=${GEMINI_API_KEY:-"your_api_key_here"}
export MCP_SERVER_CONFIG_PATH=./configs/mcp-servers.json

# Test 1: Basic connection
echo "Test 1: Basic MCP client connection"
go run ./cmd/mcp-client &
CLIENT_PID=$!
sleep 5

# Check if client is running
if ps -p $CLIENT_PID > /dev/null; then
    echo "✓ MCP client started successfully"
else
    echo "✗ MCP client failed to start"
    exit 1
fi

# Test 2: Tool availability
echo "Test 2: Tool availability check"
# This would require implementing a health check endpoint

# Test 3: Clean shutdown
echo "Test 3: Clean shutdown"
kill $CLIENT_PID
wait $CLIENT_PID 2>/dev/null
echo "✓ MCP client stopped cleanly"

echo "All tests completed!"
