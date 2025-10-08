# Q-MAW New Developer Onboarding Guide

Welcome to Q-MAW — an AI‑powered menu management and hospitality assistant. This guide helps you get productive quickly, explains the architecture, and points you to the most important code paths, configs, and workflows.

---

## TL;DR

- Run API server: `make run` (requires `GEMINI_API_KEY`)
- Health: `GET http://localhost:9005/health`
- Try a flow: `POST /generate` with `{ "input": { "prompt": "..." } }`
- SSE stream: `GET /sse`
- MCP server: `go run ./cmd/mcp-server`
- Code entrypoints:
  - API server: `cmd/main.go`
  - MCP server: `cmd/mcp-server/main.go`
  - Config: `internal/config/config.go`
  - Routes/middleware: `internal/server/server.go`
  - Flows: `internal/flows/...`
  - SSE: `internal/streaming/sse.go`
  - Auth: `internal/middleware/auth.go`, `internal/auth/...`
  - DB layer: `internal/database/...`

---

## Prerequisites

- Go 1.21+ (module targets 1.24 toolchain; Go 1.21 works for development)
- Node.js (for Genkit Developer UI)
- A Google Gemini API key in `GEMINI_API_KEY`
- Optional: PostgreSQL with `pgvector` extension for full RAG + agent features

Quick check:

- `go version`
- `node -v`
- Export: `export GEMINI_API_KEY=your_key`

---

## Quick Start

1) Install deps and run locally

```
make deps
make run
```

2) Verify endpoints

```
curl http://localhost:9005/health
curl -X POST http://localhost:9005/generate \
  -H "Content-Type: application/json" \
  -d '{"input": {"prompt": "Create a pirate-themed dessert"}}'
```

3) Start Genkit UI (optional)

```
make genkit-ui
# Visit http://localhost:4000
```

4) Run tests

```
make test
```

---

## Project Structure (What lives where)

```
cmd/                     # App entry points
  main.go                # API server bootstrap
  mcp-server/main.go     # MCP server (stdio)
  mcp-client/main.go     # MCP client (via Genkit MCP host)

internal/
  config/                # Env & provider config (AI, DB, auth)
  server/                # Gin server, routes, handlers, flow proxy
  flows/                 # Genkit flow definitions (prompt-based, tools, vision, etc.)
  streaming/             # SSE manager (clients, events, stats)
  auth/                  # JWT + API key management services
  middleware/            # Auth middlewares (Bearer, API key, optional)
  database/              # Postgres + pgvector integration + agent data models
  agent/                 # Context-aware AI agent orchestration
  mcp/                   # MCP manager using Genkit MCP host
  types/                 # Shared input/output types

prompts/                 # Dotprompt prompt files used by flows
configs/                 # JSON config (env, MCP servers)
tests/                   # API/SSE/e2e/security/perf tests
documents/               # System and planning docs (this file lives here)
```

---

## How It Boots (API Server)

1) `cmd/main.go`
- Loads config via `internal/config/config.go`
- Initializes Genkit with Google AI plugin and prompt directory
- Optionally connects to Postgres + pgvector and defines a retriever
- Registers flows (prompt-based, tool flows, TTS, dotprompt)
- Creates HTTP server (`internal/server/server.go`) and starts it

2) `internal/server/server.go`
- Configures Gin: CORS, logging, recovery, auth middleware
- Auto-registers all Genkit flows as `POST /{flow}` with body `{ "input": ... }`
- Adds `GET /health`, `GET /api` (self-doc), `GET /sse`, `GET /sse/stats`

Note: The HTTP handler’s `executeFlow` returns summarized results for some routes instead of strictly invoking typed flow functions. This is fine for scaffolding but you may want to wire direct typed flow execution for production‑grade responses.

---

## Configuration Model

File: `internal/config/config.go`

- Server: host/port/timeouts
- Genkit: project, env, telemetry, prompt dir, developer UI
- DB: connection string, embedder, pgvector config, auto-index
- AI providers: Google (default), Anthropic, OpenAI — toggled per env
- Auth: modes `bearer`, `api_key`, `both`; `RequireAuth` and skip paths per env

Set via environment variables; sensible defaults per `ENVIRONMENT` (dev/staging/production). Example:

```
SERVER_PORT=9005
GEMINI_API_KEY=...
AUTH_METHOD=both
AUTH_REQUIRE_AUTH=false
DATABASE_URL=postgres://localhost/qmaw?sslmode=disable
```

Configs directory includes example JSONs for local/prod and MCP servers.

---

## Authentication & Authorization

- Middleware: `internal/middleware/auth.go`
  - `BearerTokenAuth()` reads `Authorization: Bearer <token>` then falls back to `X-API-Key`
  - `APIKeyAuth()` prefers `X-API-Key` then falls back to Bearer
  - `OptionalAuth()` validates if present, otherwise allows anonymous
  - Permission helpers: `RequirePermission`, `RequireAnyPermission`

- API Key Manager: `internal/auth/api_key_manager.go`
  - Generate, validate, update, delete keys
  - Checks rate limits (hour/day) and logs usage
  - Keys shaped as `qmw_{env}_{userprefix}_{random}`

- JWT Service: `internal/auth/jwt_service.go`
  - Generates access/refresh tokens with embedded permissions
  - Validates/refreshes tokens; integrates with user and API key records

Defaults are lenient in dev (optional auth). Enforce auth in staging/prod with `AUTH_REQUIRE_AUTH=true` and appropriate `AUTH_METHOD`.

---

## Database & RAG

- Postgres + `pgvector` expected for full retrieval and agent features
- DB bootstrap and retriever: `internal/database/database.go`
- AI agent data: `internal/database/ai_agent.go` implements CRUD for:
  - Users, Sessions, Chats, Messages
  - Context Memory (key/value with importance)
  - API Keys and Usage Logs
- Schema lives in `internal/database/schema.sql`

RAG in prompt flows includes a simple static context demo (`rag-menu`) unless a real retriever and embeddings are configured.

---

## Flows (Genkit)

Location: `internal/flows/`

- Prompt-based flows: `prompt-based.go`
  - Basic: `vanilla`, `static-menu`
  - Advanced: `generate`, `generate-structured`, `generate-streaming`, `generate-multimodal`
  - Chat: `chat` with a simple in-memory history store
  - RAG demo: `rag-menu`
  - Tools: `tool-menu` using a `getMenu` tool that reads `testdata/menu.json`

- Vision, tools, TTS, and other flows are split across the other files in this package.

How to call flows over HTTP:

```
POST /{flow}
Content-Type: application/json
{
  "input": { ... }  // shape depends on flow type in internal/types/types.go
}
```

Tip: Inspect `internal/types/types.go` for the input/output structs used by flows.

---

## Prompts (Dotprompt)

- Prompt files live under `prompts/`
- `genkit.LookupPrompt(g, "name")` loads a prompt for flows
- The MCP server provides `prompts/list` and `prompts/get` tools to enumerate and run prompts in an MCP‑compatible way

---

## SSE (Server‑Sent Events)

- Manager: `internal/streaming/sse.go`
- Endpoints:
  - `GET /sse` — live event stream (optional `user_type` and comma‑separated `channels`)
  - `GET /sse/stats` — current client/channel counts
- Emits events such as `menu_update`, `order_status`, `generation_progress`, `analytics_update`, `notification`

Use this for real‑time UI updates in dashboards or ops tools.

---

## MCP (Model Context Protocol)

MCP Server (stdio): `cmd/mcp-server/main.go`

Exposes tools:
- `menu-generate`, `menu-query`
- `text-encode`, `hash-generate`
- `code-review`, `project-structure`, `dev-workflow`
- `database-query` (if DB configured)
- MCP‑compliant prompt tools: `prompts/list`, `prompts/get`

Run:

```
go run ./cmd/mcp-server
# Configure in clients (Claude Desktop / VS Code MCP) to run this command
```

MCP Client (via Genkit MCP host): `internal/mcp/manager.go` reads `configs/mcp-servers.json` and connects to servers using stdio/SSE.

---

## Request Lifecycle (API)

1) Client calls `POST /{flow}` with `{ "input": ... }`
2) Gin middleware applies CORS, logging, auth (Bearer/API key/optional)
3) Server handler logs and validates request body
4) Handler currently uses `executeFlow` to return a summarized response; for production, wire to typed flows for exact outputs
5) Response returned with timing metadata

---

## Local Development Workflow

- Common commands:
  - `make run` — start API server
  - `make genkit-ui` — start Genkit UI (with server running)
  - `make test` — run tests
  - `make docker-build` / `make docker-run` — container workflow

- Env tips:
  - Dev environment allows optional auth and local defaults
  - Set `DATABASE_URL` if you want DB-backed features (RAG/agent persistence)
  - To enforce auth locally: `AUTH_REQUIRE_AUTH=true`

- Code reading order for newcomers:
  1. `cmd/main.go` (bootstrap)
  2. `internal/server/server.go` (routes/middleware)
  3. `internal/flows/prompt-based.go` + `internal/types/types.go`
  4. `internal/streaming/sse.go`
  5. `internal/auth/*` and `internal/middleware/auth.go`
  6. `internal/database/*` if using Postgres/pgvector

---

## Production Considerations

- Enforce auth: `AUTH_REQUIRE_AUTH=true` and appropriate `AUTH_METHOD`
- Provide DB URL with `sslmode=require`
- Disable developer UI and telemetry per env defaults
- Replace `executeFlow` scaffolding with direct typed flow invocation
- Add proper rate limits, monitoring, and structured logging

---

## Common Pitfalls

- Missing `GEMINI_API_KEY` — flows will fail or time out
- DB not available — agent/RAG features fall back; logs warn but server runs
- Flow inputs — HTTP expects `{ "input": ... }` not raw structs
- Dev vs prod auth — dev may be open; lock down in staging/prod

---

## Glossary

- Flow: A Genkit unit of work (text generation, RAG, vision, tools)
- Prompt: A dotprompt file powering a flow’s behavior
- MCP: Model Context Protocol for tool/prompt discovery & invocation by external clients
- SSE: Server‑Sent Events for realtime one‑way streaming to clients

---

## Next Steps for New Devs

1) Run the server and hit `/api` to see live endpoints and flows
2) Read `internal/types/types.go` to understand input/output shapes
3) Add or tweak a prompt under `prompts/` and call it from a flow
4) If you need persistence or RAG, stand up Postgres with pgvector and set `DATABASE_URL`
5) If you’re integrating with MCP clients, run the MCP server and configure your client

Welcome aboard! If you get stuck, check `/api`, the logs, and this guide. Happy shipping!

---

## Feature Workflows (Mermaid)

Below are high-level workflows for the main features using Mermaid diagrams. These are simplified to convey concepts quickly.

### API Flow Execution

```mermaid
flowchart TD
  A[Client POST /flow] --> B[GIN Router]
  B --> C{Auth Required?}
  C -- No --> D[Flow Handler]
  C -- Yes --> E{Auth Method}
  E -- Bearer --> F[JWT Validate]
  E -- API_Key --> G[API Key Validate + Rate Limit]
  E -- Both --> H{Bearer Priority?}
  H -- Yes --> F
  H -- No --> G
  F --> I{Valid?}
  G --> I
  I -- No --> X[401 or 403]
  I -- Yes --> D
  D --> J[Genkit Flow]
  J --> K[Model Provider]
  K --> L[Result]
  L --> M[JSON response]
```

### Authentication Decision Flow

```mermaid
graph TD
  A[Incoming Request] --> B{AUTH_REQUIRE_AUTH?}
  B -- false --> C[OptionalAuth<br/>Validate if present]
  B -- true --> D{AUTH_METHOD}
  D -- bearer --> E[BearerTokenAuth]
  D -- api_key --> F[APIKeyAuth]
  D -- both --> G{BearerPriority?}
  G -- yes --> E
  G -- no --> F
  E --> H[Validate JWT via JWTService]
  F --> I[Validate API Key via APIKeyManager<br/>Check Rate Limits]
  H --> J{OK?}
  I --> J
  J -- no --> K[401/403]
  J -- yes --> L[Set user, permissions<br/>Proceed to handler]
```

### SSE Broadcasting

```mermaid
sequenceDiagram
  participant C1 as "Client A - GET /sse"
  participant C2 as "Client B - GET /sse"
  participant M as SSEManager
  participant P as "Producer (flows/services)"

  C1->>M: Subscribe /sse
  C2->>M: Subscribe /sse
  loop keep-alive every 30s
    M-->>C1: : keep-alive ping
    M-->>C2: : keep-alive ping
  end
  P->>M: Broadcast(SSEEvent)
  M-->>C1: event: menu_update / order_status / ...
  M-->>C2: event: menu_update / order_status / ...
```

### MCP Server Tool Invocation

```mermaid
sequenceDiagram
  participant Client as "MCP Client (Claude/VS Code)"
  participant Server as "Q-MAW MCP Server (stdio)"
  participant Genkit as Genkit Host
  participant Model as Gemini

  Client->>Server: call tool (e.g., menu-generate)
  Server->>Genkit: genkit.Generate(...)
  Genkit->>Model: prompt
  Model-->>Genkit: text
  Genkit-->>Server: tool result
  Server-->>Client: JSON payload
```

### RAG Menu Flow (pgvector or Fallback)

```mermaid
graph TD
  A[Client POST /rag-menu] --> B[Flow Logic]
  B --> C{DB retriever available?}
  C -- Yes --> D[Embed query]
  D --> E[pgvector similarity search]
  C -- No --> F[Localvec retriever]
  F --> G[Static context]
  E --> H[Top-k docs]
  G --> H
  H --> I[Compose prompt with context]
  I --> J[Genkit Generate -> Model]
  J --> K[Answer + Sources]
```

### AI Agent Conversation (Sessions/Chats/Memory)

```mermaid
sequenceDiagram
  participant Client
  participant S as API Server
  participant Sess as SessionManager
  participant Chat as ChatManager
  participant DB as Database
  participant Genkit
  participant Model as Gemini

  Client->>S: POST /ai-agent/conversation
  S->>Sess: GetActiveSession or Start
  Sess->>DB: read/write
  S->>Chat: GetActiveChat or Start
  Chat->>DB: read/write
  S->>Chat: Save user message
  Chat->>DB: insert message
  S->>DB: Load user, memory, history
  S->>Genkit: Generate(prompt with context)
  Genkit->>Model: model call
  Model-->>Genkit: text
  Genkit-->>S: response
  S->>Chat: Save AI message
  Chat->>DB: insert message
  S-->>Client: content + metadata
```

### Token Generation & Validation

```mermaid
flowchart TD
  A[POST /auth/token email] --> B[Generate Token Pair]
  B --> C[Create or Get User]
  B --> D[Create API Key if needed]
  B --> E[Generate Access and Refresh JWT]
  E --> F[Return tokens and user data]
```

### Prompt‑Based Flow Execution

```mermaid
flowchart TD
  A[Flow entry] --> B[Lookup Prompt]
  B --> C{Found?}
  C -- No --> X[Error: prompt missing]
  C -- Yes --> D[Execute with input and tools]
  D --> E[Extract output]
  E --> F[Return typed output]
```
