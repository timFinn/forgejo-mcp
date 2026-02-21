# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A Go-based MCP (Model Context Protocol) server that wraps the Forgejo REST API, enabling AI assistants to interact with Forgejo instances for repository management, issue tracking, pull requests, and more. Supports both stdio (for Claude Code) and HTTP transport modes.

## Key Commands

```bash
# Build
go build -o forgejo-mcp .

# Build production binary (static, stripped)
CGO_ENABLED=0 go build -ldflags="-s -w" -o forgejo-mcp .

# Download/tidy dependencies
go mod tidy && go mod download

# Run locally (stdio mode)
FORGEJO_URL=https://example.com FORGEJO_TOKEN=xxx ./forgejo-mcp

# Run in HTTP mode
TRANSPORT=http PORT=3000 FORGEJO_URL=https://example.com FORGEJO_TOKEN=xxx ./forgejo-mcp

# Build container
podman build -f Containerfile -t forgejo-mcp:latest .
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `FORGEJO_URL` | Yes | - | Base URL of the Forgejo instance |
| `FORGEJO_TOKEN` | Yes | - | API authentication token |
| `TRANSPORT` | No | `stdio` | Transport mode: `stdio` or `http`/`sse` |
| `PORT` | No | `3000` | HTTP port (only used in HTTP mode) |

## Architecture

```
main.go              Entry point, transport selection (stdio vs HTTP)
client.go            ForgejoClient - HTTP REST client wrapping Forgejo API v1
types.go             All request/response data structures
tools.go             Central dispatcher - RegisterAllTools()
tools_repositories.go   Repository CRUD, forking, listing
tools_issues.go         Issue CRUD, comments
tools_pull_requests.go  PR CRUD, merge, commits, files
tools_branches.go       Branch CRUD
tools_files.go          File/directory content CRUD
tools_users.go          User lookup, repos, orgs
tools_organizations.go  Org listing, members, repos
tools_releases.go       Release CRUD, tag lookup
tools_search.go         Search repos, issues, users, code
```

### Pattern

Each `tools_*.go` file follows the same pattern:
1. `Register*Tools(s, client)` - registers tools with the MCP server
2. Each tool defined via `mcp.NewTool()` with name, description, and JSON Schema parameters
3. Handler function calls `client.*()` methods and returns JSON results

### Transport Modes

- **stdio** (default): For direct Claude Code integration via `mcpServers` config
- **HTTP**: Streamable HTTP at `/mcp` endpoint + `/health` health check

## CI/CD

Forgejo Actions workflow in `.forgejo/workflows/ci.yml`:

| Job | Trigger | Description |
|-----|---------|-------------|
| **build** | push/PR to main | `go mod tidy`, `go build`, verify binary |
| **container** | push to main/tags | Build image, test with MCP protocol validation, push to registry |

**Registry:** `registry.timfinn.dev/timothy/forgejo-mcp`

**Tags:** commit SHA always; `latest` on main; version on `v*` tags

## Dependencies

- **`github.com/mark3labs/mcp-go`** - MCP protocol implementation (primary dependency)
- Go 1.23+ / Alpine-based container

## Deployment

The container defaults to HTTP mode on port 3000. Configure in Claude Code globally:

```json
{
  "mcpServers": {
    "forgejo": {
      "type": "http",
      "url": "http://host:3000/mcp"
    }
  }
}
```
