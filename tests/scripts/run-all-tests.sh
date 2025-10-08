#!/bin/bash

echo "🚀 Q-MAW Complete Test Suite"
echo "============================="

# Check if server is running
if ! curl -s http://localhost:9005/health > /dev/null; then
    echo "❌ Server is not running on localhost:9005"
    echo "💡 Please start the server first: go run cmd/main.go"
    exit 1
fi

echo "✅ Server is running, starting all tests..."
echo ""

# Test 1: API Compliance Tests
echo "📋 Running API Compliance Tests..."
echo "-----------------------------------"
go run test-api-compliance-main.go

echo ""
echo ""

# Test 2: SSE Events Test (in background)
echo "📡 Running SSE Events Test..."
echo "-----------------------------"
echo "💡 Open browser console and connect to: http://localhost:9005/sse?user_type=staff&channels=order_status,notifications,analytics"
echo "💡 Then press Enter to start SSE test..."
read -p "Press Enter to continue..."

go run test-sse-events-main.go
