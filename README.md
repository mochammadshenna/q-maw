# Q-MAW - AI-Powered Menu Management System

A comprehensive AI-powered menu management system built with Go and Firebase Genkit, designed for the **Hospitality Industry** (especially Hotel Management) and **Developer Optimization**. Features intelligent menu assistance, RAG (Retrieval-Augmented Generation), vision processing, multi-modal AI capabilities, and adherence to clean code standards and best practices.

## 🏗️ Project Structure

```bash
q-maw/
├── cmd/                    # Application entry points
│   ├── main.go            # Main application file
│   ├── mcp-server/        # MCP server implementation
│   │   └── main.go        # MCP server entry point
│   └── mcp-client/        # MCP client implementation
│       └── main.go        # MCP client entry point
├── internal/              # Internal application code
│   ├── config/           # Configuration management
│   │   └── config.go     # Environment-based configuration
│   ├── database/         # Database layer
│   │   ├── database.go   # Database operations
│   │   └── schema.sql    # Database schema
│   ├── flows/            # AI flow implementations
│   │   ├── advanced.go   # Advanced generation flows
│   │   ├── basic.go      # Basic AI flows
│   │   ├── chat.go       # Chat and session management
│   │   ├── dotprompt.go  # Dotprompt-based flows
│   │   ├── rag.go        # RAG (Retrieval-Augmented Generation)
│   │   ├── tools.go      # Tool-based flows
│   │   └── vision.go     # Vision and image processing
│   ├── mcp/              # MCP client/server implementation
│   │   ├── client.go     # Single MCP server client wrapper
│   │   └── manager.go    # Multiple MCP servers manager wrapper
│   ├── server/           # HTTP server implementation
│   │   └── server.go     # Server setup and routing
│   └── types/            # Data structures
│       └── types.go      # Type definitions
├── prompts/              # Dotprompt files
│   ├── menu-assistant.prompt
│   ├── menu-item-generator.prompt
│   └── vision-menu-reader.prompt
├── testdata/             # Test data and sample files
├── data/                 # Runtime data storage
│   ├── vector/          # Vector store data
│   └── chat/            # Chat history data
├── configs/             # Configuration files
│   ├── mcp-servers.json # MCP server configurations
│   ├── local-dev.json   # Development configuration
│   └── production.json  # Production configuration
├── scripts/             # Utility scripts
│   └── test-mcp-client.sh # MCP client testing script
├── build/               # Build artifacts
├── Makefile            # Build and development commands
├── Dockerfile          # Container configuration
├── docker-compose.yml  # Multi-container setup
├── run-mcp-server.sh   # MCP server startup script
└── env.example         # Environment configuration template
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or later
- Node.js (for Genkit CLI)
- Gemini API key

### Installation

1. **Clone and setup:**

   ```bash
   git clone <repository-url>
   cd q-maw
   make setup
   ```

2. **Configure environment:**

   ```bash
   cp env.example .env
   # Edit .env and add your GEMINI_API_KEY
   ```

3. **Run the application:**

   ```bash
   make run
   ```

## 🔌 MCP Integration

Q-MAW supports **Model Context Protocol (MCP)** in two modes:

### MCP Server Mode

Q-MAW can run as an **MCP server**, making its tools available to MCP-compatible clients like Claude Desktop, VS Code with MCP, and other AI tools.

### MCP Client Mode  

Q-MAW can also run as an **MCP client**, consuming tools from external MCP servers to enhance its capabilities.

### Running as MCP Server

1. **Start the MCP server:**

   ```bash
   ./run-mcp-server.sh
   ```

   Or manually:

   ```bash
   export GEMINI_API_KEY=your_api_key_here
   go run ./cmd/mcp-server
   ```

2. **Configure your MCP client** to use the server:

   **For Claude Desktop** (add to `claude_desktop_config.json`):

   ```json
   {
     "mcpServers": {
       "q-maw": {
         "command": "/path/to/q-maw/run-mcp-server.sh"
       }
     }
   }
   ```

   **For VS Code with MCP extension**:

   ```json
   {
     "mcp.servers": {
       "q-maw": {
         "command": "/path/to/q-maw/run-mcp-server.sh"
       }
     }
   }
   ```

### Running as MCP Client

1. **Start the MCP client:**

   ```bash
   make mcp-client
   ```

   Or manually:

   ```bash
   export GEMINI_API_KEY=your_api_key_here
   go run ./cmd/mcp-client
   ```

2. **Configure MCP servers** in `configs/mcp-servers.json`:

   ```json
   {
     "servers": [
       {
         "name": "time-server",
         "type": "stdio",
         "command": "uvx",
         "args": ["mcp-server-time"],
         "enabled": true
       }
     ]
   }
   ```

### Available MCP Tools

**When running as MCP server**, Q-MAW exposes the following tools:

- **`menu-generate`** - Generate creative menu items for themed restaurants
- **`menu-query`** - Answer questions about menu items using AI
- **`text-encode`** - Encode/decode text using various methods
- **`hash-generate`** - Generate hash values for text
- **`code-review`** - Perform comprehensive code review
- **`project-structure`** - Generate project structure for given requirements
- **`dev-workflow`** - Get guidance for development workflow and next steps
- **`database-query`** - Query database using RAG (if database is configured)

**When running as MCP client**, Q-MAW can consume tools from external MCP servers:

- **Single Server Mode** - Connect to one MCP server
- **Multiple Server Mode** - Connect to multiple MCP servers simultaneously
- **Dynamic Tool Discovery** - Automatically discover and use available tools
- **AI Integration** - Use external tools with Gemini AI for enhanced responses

### Testing MCP Server

You can test the MCP server using the MCP Inspector:

```bash
# Install MCP Inspector
npm install -g @modelcontextprotocol/inspector

# Test the server
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server
```

### MCP Server Configuration

The MCP server uses the same configuration as the main application. Key environment variables:

```bash
# Required
GEMINI_API_KEY=your_gemini_api_key_here

# Optional
DATABASE_URL=postgres://localhost/qmaw?sslmode=disable
DB_AUTO_INDEX=false
GENKIT_PROMPT_DIR=prompts
```

## 🛠️ Development

### Available Make Commands

```bash
# Build and run
make build          # Build the application
make run            # Run with Genkit Developer UI
make run-dev        # Run in development mode
make run-prod       # Run in production mode

# Development
make test           # Run tests
make lint           # Run linter
make fmt            # Format code
make clean          # Clean build artifacts

# Docker
make docker-build   # Build Docker image
make docker-run     # Run Docker container

# MCP
make mcp-client     # Run MCP client
make mcp-client-dev # Run MCP client in development mode
make mcp-client-prod # Run MCP client in production mode
make mcp-client-test # Test MCP client connections

# Utilities
make health         # Check application health
make genkit-ui      # Start Genkit UI only
make setup          # Initial project setup
```

### Environment Configuration

Key environment variables:

```bash
# AI Configuration
GEMINI_API_KEY=your_gemini_api_key_here
AI_MODEL_NAME=googleai/gemini-2.5-flash
AI_EMBEDDER_NAME=text-embedding-004
AI_TEMPERATURE=0.7
AI_MAX_TOKENS=1000

# Server Configuration
SERVER_PORT=8080
SERVER_HOST=localhost

# Genkit Configuration
GENKIT_PROJECT_ID=q-maw
GENKIT_ENV=dev
GENKIT_TELEMETRY=true
GENKIT_DEVELOPER_UI=true
```

## 🎯 Available Flows

### Basic Flows

- `vanilla` - Simple AI assistant for general hospitality queries
- `static-menu` - Predefined menu responses for hotel restaurants

### Advanced Flows

- `generate` - Basic text generation with clean code standards
- `generate-structured` - JSON structured output for consistent data
- `generate-streaming` - Real-time streaming for responsive UX
- `generate-multimodal` - Image + text processing for menu analysis
- `generate-cached` - Response caching for performance optimization
- `generate-jsonl` - JSONL format output for data processing
- `generate-with-functions` - Function-based prompts for modular design

### Specialized Flows

- `chat` - Multi-turn conversations for guest interactions
- `tool-menu` - Dynamic menu with tools for hotel management
- `index-menu` - Vector indexing for menu search optimization
- `rag-menu` - Context-aware responses using RAG architecture
- `read-menu` - Image text extraction for digital menu processing
- `vision-menu` - Image-based Q&A for menu analysis

### Dotprompt Flows

- `dotprompt-menu-assistant` - Prompt-based menu assistance
- `dotprompt-menu-generator` - Prompt-based item generation
- `dotprompt-vision-reader` - Prompt-based vision processing

## 🔧 API Endpoints

### Health Check

```bash
GET /health
```

### Flow Execution

```bash
POST /{flow-name}
Content-Type: application/json

{
  "input": "your input data"
}
```

### API Documentation

```bash
GET /api
```

## 🐳 Docker Deployment

### Build and Run

```bash
make docker-build
make docker-run
```

### Docker Compose

```bash
docker-compose up -d
```

## 🧪 Testing

### Health Check

```bash
make health
```

### Manual Testing

```bash
# Test basic flow
curl -X POST http://localhost:9005/vanilla \
  -H "Content-Type: application/json" \
  -d '{"question": "What do you recommend?"}'

# Test structured generation
curl -X POST http://localhost:9005/generate-structured \
  -H "Content-Type: application/json" \
  -d '{"prompt": "Create a pirate-themed dessert"}'
```

## 🔍 Genkit Developer UI

Access the Genkit Developer UI at: <http://localhost:4000>

Features:

- Interactive flow testing
- Prompt management
- Tool execution
- Real-time monitoring
- Performance analytics

## 📚 Architecture

### Core Components

1. **Configuration System** (`internal/config/`)
   - Environment-based configuration
   - Type-safe configuration structs
   - Default value management

2. **Flow Management** (`internal/flows/`)
   - Modular flow implementations
   - Separation of concerns
   - Reusable components

3. **Server Layer** (`internal/server/`)
   - HTTP server implementation
   - Route management
   - Health checks

4. **Type System** (`internal/types/`)
   - Centralized type definitions
   - Input/output structures
   - JSON serialization

### AI Capabilities

- **Text Generation**: Multiple models and configurations for hospitality content
- **Structured Output**: JSON schema validation for consistent data formats
- **Streaming**: Real-time response generation for responsive guest interactions
- **Multimodal**: Image + text processing for menu and facility analysis
- **RAG**: Context-aware responses with vector search for hotel knowledge
- **Tool Calling**: Dynamic function execution for modular hotel management
- **Chat Management**: Multi-turn conversations for guest service excellence

## 🚀 Production Deployment

### Environment Setup

```bash
export GENKIT_ENV=prod
export GENKIT_TELEMETRY=false
export GENKIT_DEVELOPER_UI=false
```

### Performance Optimization

- Enable response caching for hospitality queries
- Configure appropriate timeouts for guest interactions
- Set up monitoring and logging for hotel operations
- Use production-grade vector store for menu search
- Implement clean code standards for maintainability

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Follow the [Development Standards](development-standards.md)
4. Make your changes with clean code principles
5. Run tests and linting
6. Submit a pull request

### Development Guidelines

- Follow SOLID principles and clean architecture
- Maintain hospitality industry relevance
- Ensure code quality and maintainability
- Use proper error handling and validation
- Include comprehensive tests and documentation

## 📄 License

This project is licensed under the MIT License.

## 📚 Documentation

## 🆘 Support

For issues and questions:

- Check the [Genkit Documentation](https://genkit.dev)
- Review the [Firebase Genkit Sample Repository](https://github.com/nozomi-koborinai/firebase-genkit-sample)
- Open an issue in this repository

---

**Q-MAW** - Intelligent with AI✨
