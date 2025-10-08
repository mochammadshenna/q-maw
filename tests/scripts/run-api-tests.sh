#!/bin/bash

echo "🚀 Running Q-MAW API Compliance Tests"
echo "====================================="

# Check if server is running
if ! curl -s http://localhost:9005/health > /dev/null; then
    echo "❌ Server is not running on localhost:9005"
    echo "💡 Please start the server first: go run cmd/main.go"
    exit 1
fi

echo "✅ Server is running, starting tests..."
echo ""

# Run the API compliance tests
go run test-api-compliance-main.go
