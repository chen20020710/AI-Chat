# AI Chat

A private-deployment AI chat platform with MCP tool passthrough, built for enterprise-internal use. Users are **admin-provisioned only** — no self-registration path.

- **Backend**: Go 1.25 · Gin · GORM · MySQL · Redis
- **Frontend**: Vue 3 · TypeScript · Pinia · uni-app (H5)
- **Deploy**: Docker Compose

---

## Features

### Chat
- Streaming SSE chat with built-in models (OpenAI-compatible API), third-party webhooks, or **MCP direct passthrough** (no LLM in the path — requests are forwarded straight to an MCP tool).
- Session / message persistence, markdown rendering, source drawer, thought summary.
- Three agent types: `builtin` · `thirdparty` · `mcp`.

### MCP Tool Passthrough Agent
Route a chat agent directly to an MCP tool without wiring any model. Great for RAG / knowledge-base backends that already handle retrieval + LLM server-side.

```
user message ──► MCP toolset.Dispatch(toolName, {message: content}) ──► streamed result
                  bypasses LLM entirely
```

### MCP Lab
A three-column workbench (`#/pages/mcp-lab/index`) to prototype MCP tools: discover remote servers, auto-generate a dynamic JSON-Schema form, dispatch, and inspect the raw JSON result.

### Admin Panel
- Users · Agents · Models · Tools (MCP / Function / HTTP).
- Admin-only user creation (no self-registration).
- MCP tool form with dual modes: visual table or raw JSON config.

---

## Quick Start

```bash
# 1. Clone
git clone <your-private-repo> ai-chat && cd ai-chat

# 2. Configure
cp server/config/config.yaml server/config/config.local.yaml
# Edit JWT secret, DB DSN, Redis, model keys, initial admin phone.

# 3. Launch
docker compose up -d --build

# 4. Open
# http://localhost:8081
```

Default credentials are written to `server/config/config.local.yaml` under `auth.initialAdmin` — **change the phone number in production**.

---

## Repository Layout

```
ai-chat/
├── docker-compose.yml          # mysql + redis + server + web
├── server/                     # Go backend
│   ├── cmd/server/main.go
│   ├── config/config.yaml
│   ├── internal/
│   │   ├── handler/            # HTTP handlers
│   │   ├── service/             # Business logic (auth, chat, tools)
│   │   ├── repository/          # GORM access
│   │   ├── middleware/          # JWT auth, admin gate
│   │   ├── model/               # User, Agent, Tool, Session...
│   │   ├── router/router.go
│   │   └── pkg/                 # jwt, llm client, sse, response
│   ├── Dockerfile
│   └── go.mod
├── AI_CHAT_UI/                  # Vue3 + uni-app H5 frontend
│   ├── src/
│   │   ├── pages/               # chat · login · admin · mcp-lab
│   │   ├── components/          # chat · admin · common
│   │   ├── api/                 # typed HTTP client
│   │   ├── store/               # Pinia
│   │   └── types/index.ts
│   ├── Dockerfile               # nginx-served H5 static
│   ├── nginx.conf               # /api → server:8080 proxy
│   └── package.json
└── docs/                        # Design docs (zh-CN)
```

---

## Environment Variables

| Env | File | Purpose |
|---|---|---|
| `APP_JWT_SECRET` | `server/config/config.local.yaml` | JWT signing — rotate on deploy |
| `DB_DSN` | same | e.g. `user:pass@tcp(mysql:3306)/ai_chat?parseTime=true` |
| `REDIS_ADDR` | same | e.g. `redis:6379` |
| `ADMIN_INITIAL_PHONE` | same | First admin login; change after first deploy |

---

## API Overview

All API under `/api/v1`. Auth routes (`/auth/*`) are public. Everything else requires `Authorization: Bearer <token>`. Admin routes are additionally gated by the `admin` role.

| Method | Path | Purpose |
|---|---|---|
| POST | `/auth/email` | Email + password login |
| POST | `/auth/sms` | Phone + SMS code login |
| POST | `/auth/wechat` | WeChat OAuth code → token |
| POST | `/auth/logout` | Invalidate token |
| GET  | `/auth/me` | Current user profile |
| POST | `/chat` | Start/resume streaming chat (SSE) |
| POST | `/tools/mcp-discover` | Discover tools on a configured MCP ToolPlugin |
| POST | `/tools/mcp-dispatch` | One-shot MCP tool dispatch (used by MCP Lab) |
| GET  | `/admin/users` · POST · PATCH · DELETE | Admin user CRUD |
| GET  | `/admin/agents` · POST · PATCH · DELETE | Agent CRUD (incl. MCP passthrough type) |
| GET  | `/admin/models` · POST · PATCH · DELETE | LLM model registry |
| GET  | `/admin/tools` · POST · PATCH · DELETE | Tool registry (function / http / mcp) |

### MCP Agent Config

An `Agent` with `type: "mcp"` has no `modelId`. Instead it references a `ToolPlugin` that carries the MCP server config:

```json
{
  "type": "mcp",
  "config": {
    "toolPlugin": "<tool_plugin_id>",
    "toolName":   "chat",
    "toolArgKey": "message",
    "timeoutMs":  60000
  }
}
```

`toolName` is matched suffix-against the namespaced declaration returned by MCP tool runtime (`{plugin}_{server}_{remote}`), so you can usually paste the remote name as-is.

---

## Tool Timeouts

| Tool kind | Default timeout | Max allowed | Per-tool override |
|---|---|---|---|
| Function  | 60 s | 120 s | `config.timeoutMs` |
| HTTP      | 60 s | 120 s | `config.timeoutMs` |
| MCP       | 60 s | 120 s | `config.timeoutMs` |

Increase to 120 s for slow RAG backends.

---

## Security Notes

- **No self-registration.** New accounts can only be created via `POST /admin/users` by an admin, or by a pre-seeded initial admin phone at first boot.
- **Passwords** are bcrypt-hashed before storage (cost 10).
- **MCP tool auth tokens** (Bearer / API key / Basic) are **never echoed back** on `GET /admin/tools`. They are shown as masked on the UI; editing an existing tool preserves the original headers unless you explicitly supply new ones.
- **HTTPS** is expected behind your reverse proxy / LB. The Docker Compose nginx is HTTP-only.
- **JWT secret** must be rotated per-environment.

---

## Known Limitations

- `auth_test.go` assumes the legacy "auto-register on first email login" behavior; those tests will fail. This is intentional — production behavior has been tightened.
- The Dockerfile builds frontend and server on the host machine only. For CI, add a smoke step that runs `go build ./...` and `npm run type-check`.
- Web-search tool times out over Chinese networks by default — swap in your own MCP search plugin or a domestic API backend.

---

## License

Internal use only. Not open source.
