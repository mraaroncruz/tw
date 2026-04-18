# tw

CLI for inspecting running Phoenix applications via [Tidewave](https://github.com/tidewave-ai/tidewave_phoenix).

Talks directly to Tidewave's HTTP endpoint using JSON-RPC 2.0 — no MCP server, no dependencies beyond Go stdlib.

## Install

```bash
go install github.com/mraaroncruz/tw@latest
```

Or build from source:

```bash
git clone https://github.com/mraaroncruz/tw.git
cd tw && go build -o tw .
```

## Prerequisites

Your Phoenix app needs `tidewave_phoenix` as a dev dependency:

```elixir
# mix.exs
defp deps do
  [{:tidewave_phoenix, "~> 0.5", only: :dev}]
end
```

With the plug in `endpoint.ex`:

```elixir
if code_reloading? do
  plug Tidewave
end
```

## Usage

```
tw — Tidewave CLI for inspecting Phoenix apps

  eval <code>            Evaluate Elixir code
  logs                   Fetch recent log entries
  docs <ref>             Get module/function documentation
  source <ref>           Get source file location
  sql <query>            Execute a SQL query
  schemas                List all Ecto schemas
  search <query>         Search HexDocs
```

### Configuration

```bash
# Default: http://localhost:4000
export TIDEWAVE_URL=http://localhost:4000

# Or per-call:
tw -u http://localhost:4001 logs
```

### Examples

```bash
# Evaluate Elixir code
tw eval 'Enum.map(1..5, &(&1 * 2))'
tw eval --json 'System.get_env()'

# Fetch logs
tw logs --tail 50
tw logs --level error --grep "timeout"

# Get docs
tw docs Enum.map/2
tw docs c:GenServer.handle_call

# Find source locations
tw source MyApp.Accounts.User
tw source dep:phoenix

# Query the database
tw sql 'SELECT count(*) FROM users'
tw sql --repo MyApp.Repo 'SELECT id::text, email FROM users LIMIT 10'

# List schemas
tw schemas

# Search HexDocs
tw search 'genserver timeout'
tw search --packages phoenix,ecto 'associations'

# Pipe from stdin
echo 'SELECT 1' | tw sql
cat query.sql | tw sql
```

## How it works

Tidewave exposes a JSON-RPC 2.0 endpoint at `/tidewave/mcp` on your Phoenix app. `tw` sends POST requests directly to this endpoint — each command maps to a Tidewave tool:

| Command | Tidewave tool | Description |
|---------|--------------|-------------|
| `eval` | `project_eval` | Evaluate Elixir in the running BEAM |
| `logs` | `get_logs` | Read from the captured log buffer |
| `docs` | `get_docs` | Fetch docs from compiled .beam files |
| `source` | `get_source_location` | Resolve module/function to file:line |
| `sql` | `execute_sql_query` | Run SQL against Ecto repos (50 row limit) |
| `schemas` | `get_ecto_schemas` | Scan build path for schema modules |
| `search` | `search_package_docs` | Query hexdocs.pm scoped to project deps |

No initialization handshake is needed — each request is stateless.

## Security

Tidewave only accepts connections from localhost by default. Remote access must be explicitly enabled in the Phoenix app's Tidewave config. Requests with an `Origin` header are rejected (CSRF protection).

**This is a dev tool.** Don't run Tidewave in production.
