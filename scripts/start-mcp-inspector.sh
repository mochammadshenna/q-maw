#!/bin/bash
# Q-MAW MCP Inspector Startup Script

echo "🚀 Starting Q-MAW MCP Inspector..."
echo "=================================="

# Kill any existing processes
echo "🔄 Cleaning up existing processes..."
pkill -f "inspector" 2>/dev/null || true
pkill -f "mcp-server" 2>/dev/null || true

# Set environment variables
export GEMINI_API_KEY=AIzaSyCgrCRB5lY4prg50rnZKiGSNOfmk71kNoU

# Change to project directory
cd "$(dirname "$0")"

echo "📡 Starting MCP Inspector..."
echo "Environment: GEMINI_API_KEY set"
echo "Command: go run ./cmd/mcp-server"
echo ""

# Start MCP Inspector
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server

echo ""
echo "✅ MCP Inspector should now be available at:"
echo "   http://localhost:6274"
echo ""
echo "🔧 Available Tools:"
echo "   - text-encode (tested working)"
echo "   - hash-generate"
echo "   - menu-generate (AI-powered)"
echo "   - menu-query (AI-powered)"
echo "   - code-review"
echo "   - project-structure"
echo "   - dev-workflow"
echo "   - database-query"
echo ""
echo "📖 For detailed usage, see: documents/mcp-inspector-guide.md"
