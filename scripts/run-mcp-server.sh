#!/bin/bash
# Copyright 2025 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#
# SPDX-License-Identifier: Apache-2.0

# Q-MAW MCP Server Startup Script
# This script starts the Q-MAW application as an MCP server for use with
# Claude Desktop, VS Code with MCP, and other MCP-compatible clients.

# Set up Go environment automatically
export GOMODCACHE="$HOME/go/pkg/mod"
export GOPATH="$HOME/go"
export GOCACHE="$HOME/Library/Caches/go-build"

# Get the directory of this script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Change to the project directory
cd "$SCRIPT_DIR"

# Check if GEMINI_API_KEY is set
if [ -z "$GEMINI_API_KEY" ]; then
    echo "Warning: GEMINI_API_KEY environment variable is not set."
    echo "Please set it with: export GEMINI_API_KEY=your_api_key_here"
    echo "Continuing anyway..."
fi

# Check if DATABASE_URL is set (optional)
if [ -z "$DATABASE_URL" ]; then
    echo "Info: DATABASE_URL not set. Database features will be disabled."
    echo "To enable database features, set: export DATABASE_URL=postgres://localhost/qmaw?sslmode=disable"
fi

echo "Starting Q-MAW MCP Server..."
echo "=================================="
echo "Server: q-maw"
echo "Version: 1.0.0"
echo "Transport: stdio"
echo "=================================="

# Run the MCP server
/usr/local/go/bin/go run ./cmd/mcp-server
