# ML Agent Dashboard

A lightweight web dashboard that receives, stores, and visualizes security scan results from [ml-agent-scanner](../ml-agent-scanner). The scanner discovers AI coding agents on your system and detects exposed secrets; the dashboard ingests those reports via webhook and provides a browsable UI for monitoring findings over time.

## How It Works

```
ml-agent-scanner (scheduled)
        │
        │  POST /api/webhook  (full JSON report)
        ▼
┌──────────────────┐     SQLite     ┌──────────────┐
│  Go API Server   │ ◄────────────► │  Dashboard   │
│  (webhook + REST)│                │  Browser UI  │
└──────────────────┘                └──────────────┘
```

1. The scanner runs on a schedule and produces a JSON report
2. The report is POSTed to `http://localhost:8080/api/webhook`
3. The dashboard stores the report in SQLite (summary fields + raw JSON + indexed secrets)
4. The browser fetches data via REST API and renders 5 views

## Quick Start

```bash
cd ml-agent-dashboard
make                    # Build
make run                # Start server on :8080

# Test with a sample report:
curl -X POST http://localhost:8080/api/webhook \
  -H "Content-Type: application/json" \
  -d @../ml-agent-scanner/scan-results/scan-report.json
```

Open `http://localhost:8080` in your browser.

## Installation

### Build from source

Requires **Go 1.21+** with CGo enabled (for SQLite).

```bash
git clone <repo-url>
cd ml-agent-dashboard
make              # Builds ./ml-agent-dashboard
```

### Run

```bash
make run          # Build + start on port 8080
```

### CLI Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | `8080` | HTTP server port |
| `-db` | `dashboard.db` | SQLite database file path |
| `-version` | false | Print version and exit |

## Scanner Integration

Configure ml-agent-scanner to send its report to the dashboard:

```bash
# In /etc/ml-agent-scanner/ml-agent-scanner.conf (Linux)
NOTIFY_WEBHOOK="http://localhost:8080/api/webhook"

# Or in ~/.config/ml-agent-scanner/ml-agent-scanner.conf (macOS Agent)
NOTIFY_WEBHOOK="http://localhost:8080/api/webhook"
```

The scanner sends the full JSON report as the POST body. The dashboard ingests the complete report including agents, configs, MCP servers, and detected secrets.

### Manual ingestion

```bash
curl -X POST http://localhost:8080/api/webhook \
  -H "Content-Type: application/json" \
  -d @scan-results/scan-report.json
```

## API Reference

### Webhook

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/webhook` | Receive full scan report from scanner |

**Request body:** Complete JSON report from ml-agent-scanner.

**Response:**
```json
{ "ok": true, "scan_id": 42 }
```

### Scans

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/scans` | List scans (paginated) |
| `GET` | `/api/scans/:id` | Get full scan report with agents |
| `GET` | `/api/scans/latest` | Get most recent scan |
| `DELETE` | `/api/scans/:id` | Delete a scan (cascades to secrets) |

**Query params:** `limit` (default 50, max 200), `offset` (default 0)

### Secrets

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/secrets` | List secrets with filters |

**Query params:**

| Param | Description |
|-------|-------------|
| `severity` | Filter by severity (`critical`, `exposed`, `high`, `medium`, `low`) |
| `service` | Filter by service name (`OpenAI`, `AWS`, `GitHub`, etc.) |
| `agent` | Filter by agent name (`claude-code`, `cursor`, etc.) |
| `scan_id` | Filter by scan ID |
| `limit` | Max results (default 100, max 500) |
| `offset` | Pagination offset |

**Response:** Array of secret objects ordered by severity (exposed > critical > high > medium > low):
```json
[
  {
    "id": 1, "scan_id": 42, "type": "api_key", "service": "OpenAI",
    "severity": "critical", "location": "/home/user/.claude/config.json",
    "masked_value": "sk-...xxxx", "agent_name": "claude-code", "line": 15
  }
]
```

### Aggregates

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/stats` | Aggregated statistics across all scans |
| `GET` | `/api/history` | Scan history for timeline (last N days) |
| `GET` | `/api/filters/:column` | Distinct values for a column |

**`/api/stats` response:**
```json
{
  "total_scans": 50, "total_secrets": 340,
  "critical_secrets": 12, "exposed_secrets": 30,
  "high_secrets": 45, "medium_secrets": 120,
  "world_readable_files": 8,
  "total_agents": 150, "total_mcp_servers": 85
}
```

**`/api/history` query:** `days` (default 30)

**`/api/filters/:column` valid columns:** `service`, `severity`, `agent_name`

### Health

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check |

```json
{ "status": "ok", "secrets": 340 }
```

## Frontend

The dashboard is a single-page application with hash-based routing (`#/view`). No build step, no framework — vanilla HTML/CSS/JS.

### Views

| Route | View | Description |
|-------|------|-------------|
| `#/` | Dashboard | Summary cards, severity breakdown bar, latest scan |
| `#/scans` | Scan List | Table of all scans with severity badges |
| `#/scans/:id` | Scan Detail | Full report with agents, configs, MCP servers, secrets |
| `#/secrets` | Secrets | Filterable/sortable table of all secrets |
| `#/agents` | Agents | Agent cards from latest scan with full config details |
| `#/history` | History | Timeline of scans over the past 90 days |

### Dashboard (`#/`)

- 8 stat cards: Total Scans, Total Secrets, Critical, Exposed, High, Medium, Agents, MCP Servers
- Severity breakdown bar (proportional colored segments)
- World-readable files warning (when count > 0)
- Latest scan summary with hostname, platform, timestamp

### Scans (`#/scans`)

- Paginated table: ID, Time, Hostname, Platform, Agents, Secrets, Critical/Exposed badges
- Click "View" to see full scan detail
- Delete button per scan

### Secrets (`#/secrets`)

- Three dropdown filters: Severity, Service, Agent — populated dynamically from the API
- Text search with 300ms debounce
- Color-coded severity badges
- Links to parent scan

### Agents (`#/agents`)

- Cards per agent showing type (CLI/IDE/Desktop), config count, MCP server count
- Config file paths with format badges and WORLD-READABLE warnings
- MCP server table: name, transport, command, URL, environment variables
- Detected secrets with severity badges

### History (`#/history`)

- Timeline view of past 90 days
- Each entry shows scan time, hostname, secret counts with severity badges
- Red dot for scans with secrets, blue dot for clean scans

## Database

SQLite with WAL journal mode. Created automatically on first run.

### Schema

```sql
CREATE TABLE scans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scan_time TEXT NOT NULL,
    hostname TEXT,
    platform TEXT,
    total_agents INTEGER DEFAULT 0,
    total_configs INTEGER DEFAULT 0,
    total_mcp_servers INTEGER DEFAULT 0,
    total_secrets INTEGER DEFAULT 0,
    critical_secrets INTEGER DEFAULT 0,
    high_secrets INTEGER DEFAULT 0,
    medium_secrets INTEGER DEFAULT 0,
    exposed_secrets INTEGER DEFAULT 0,
    world_readable_files INTEGER DEFAULT 0,
    agents_json TEXT,
    raw_json TEXT,
    created_at TEXT DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE secrets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scan_id INTEGER REFERENCES scans(id) ON DELETE CASCADE,
    type TEXT,
    service TEXT,
    severity TEXT,
    location TEXT,
    masked_value TEXT,
    context TEXT,
    agent_name TEXT,
    line INTEGER,
    created_at TEXT DEFAULT CURRENT_TIMESTAMP
);
```

**Indexes:** `idx_secrets_severity`, `idx_secrets_scan_id`, `idx_secrets_service`, `idx_scans_time`

## Project Structure

```
ml-agent-dashboard/
├── main.go                     # Server entry point, flag parsing, static file resolution
├── go.mod                      # Go module (single dep: go-sqlite3)
├── Makefile                    # Build targets: build, run, clean
├── models/
│   └── types.go                # Data types matching scanner JSON output
├── db/
│   ├── db.go                   # SQLite init, WAL mode, schema migration
│   ├── queries.go              # All SQL: insert, query, aggregate, filter
│   └── types.go                # Type aliases re-exported from models
├── api/
│   ├── router.go               # HTTP mux, static file serving, /health
│   ├── middleware.go           # CORS, logging
│   ├── webhook.go              # POST /api/webhook handler
│   ├── scans.go                # Scan list/delete handlers
│   └── secrets.go              # Secrets, history, stats, filters handlers
└── web/
    ├── index.html              # SPA shell with sidebar navigation
    ├── css/
    │   └── style.css           # Dark theme (476 lines, CSS variables, responsive)
    └── js/
        ├── api.js              # API client (fetch wrapper)
        ├── app.js              # Hash router, view switching
        └── views/
            ├── dashboard.js    # Overview cards + severity bar
            ├── scans.js        # Scan list table + detail view
            ├── secrets.js      # Filterable secrets table
            ├── agents.js       # Agent cards with configs/MCP
            └── history.js      # Timeline view
```

## Build Targets

```bash
make          # Build server binary
make run      # Build + start on port 8080
make clean    # Remove binary and database
make tidy     # Run go mod tidy
make help     # Show available targets
```

## Configuration

The dashboard requires no configuration file. All settings are via CLI flags:

```bash
# Default
./ml-agent-dashboard

# Custom port and database
./ml-agent-scanner -port 3000 -db /var/lib/dashboard/data.db

# Show version
./ml-agent-dashboard -version
```

### Static Files

The server looks for the `web/` directory:
1. Next to the executable (for installed deployments)
2. In the current working directory (for development)

## Design Decisions

- **No shared module with scanner.** The dashboard duplicates the scanner's type definitions in `models/types.go` to avoid a compile-time dependency. The two projects are connected only by the webhook HTTP contract.
- **Raw JSON preserved.** Each scan stores the complete original report as `raw_json` in SQLite. Detail views deserialize from this blob rather than reconstructing from normalized tables.
- **Stats use MAX for agents/MCP.** `total_agents` and `total_mcp_servers` report the peak value across all scans (infrastructure exposure), while secret counts are cumulative.
- **Client-side search.** The secrets view fetches up to 500 rows and filters in JavaScript, keeping the API simple.
- **No authentication.** The webhook and API are open. This is intended for local/development use. Add a reverse proxy with auth for production.
- **CORS is permissive (`*`).** Appropriate for local development.
- **Cascade deletes.** Deleting a scan removes all associated secrets via `ON DELETE CASCADE`.

## Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/mattn/go-sqlite3` v1.14.48 | SQLite driver (CGo) |

Everything else (HTTP server, JSON parsing, HTML templating) uses the Go standard library. The frontend has zero external dependencies.
