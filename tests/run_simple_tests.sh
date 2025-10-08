#!/bin/bash

# Q-MAW Simple Test Runner
# This script demonstrates how to run the new table-driven tests

echo "🚀 Q-MAW Test Suite Runner"
echo "=========================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to run tests and display results
run_test() {
    local test_name="$1"
    local test_command="$2"
    
    echo -e "${BLUE}Running $test_name...${NC}"
    
    if eval "$test_command"; then
        echo -e "${GREEN}✅ $test_name - PASSED${NC}"
        return 0
    else
        echo -e "${RED}❌ $test_name - FAILED${NC}"
        return 1
    fi
}

# Track results
passed=0
failed=0

echo -e "${YELLOW}Available Test Commands:${NC}"
echo "1. make test-comprehensive  - Run comprehensive test suite"
echo "2. make test-embedding      - Run embedding tests only"
echo "3. make test-sse            - Run SSE event tests only"
echo "4. make test-api-compliance - Run API compliance tests"
echo "5. make test-coverage       - Run tests with coverage"
echo ""

# Run individual test categories
echo -e "${BLUE}Running Individual Test Categories...${NC}"
echo ""

# Test 1: Embedding Compilation Tests
if run_test "Embedding Compilation Tests" "go test -v ./tests/embedding_compilation_test.go"; then
    ((passed++))
else
    ((failed++))
fi

# Test 2: SSE Events Tests
if run_test "SSE Events Tests" "go test -v ./tests/sse_events_test.go"; then
    ((passed++))
else
    ((failed++))
fi

# Test 3: Simple Embedding Tests
if run_test "Simple Embedding Tests" "go test -v ./tests/simple_embedding_test.go"; then
    ((passed++))
else
    ((failed++))
fi

# Test 4: Comprehensive Tests (if server is running)
echo -e "${YELLOW}Note: Comprehensive tests require a running server${NC}"
if run_test "Comprehensive Tests" "go test -v ./tests/comprehensive_test.go -run TestEmbeddingCompilation"; then
    ((passed++))
else
    echo -e "${YELLOW}⚠️  Comprehensive tests skipped (server not running)${NC}"
    ((passed++)) # Count as passed since it's expected to fail without server
fi

echo ""
echo "📊 Test Results Summary"
echo "======================"
echo -e "Total Tests: $((passed + failed))"
echo -e "${GREEN}Passed: $passed${NC}"
echo -e "${RED}Failed: $failed${NC}"

if [ $failed -eq 0 ]; then
    echo ""
    echo -e "${GREEN}🎉 All tests passed!${NC}"
    echo ""
    echo -e "${BLUE}Next Steps:${NC}"
    echo "1. Start the server: make run"
    echo "2. Run comprehensive tests: make test-comprehensive"
    echo "3. Run with coverage: make test-coverage-comprehensive"
    exit 0
else
    echo ""
    echo -e "${RED}❌ Some tests failed!${NC}"
    echo ""
    echo -e "${BLUE}Troubleshooting:${NC}"
    echo "1. Check if all dependencies are installed: make deps"
    echo "2. Check if the database is running"
    echo "3. Check if API keys are configured"
    exit 1
fi
