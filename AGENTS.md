# urapi - Universal Resource API

A Go-based universal resource API that accepts anything and produces anything, powered by an LLM.

## Project Structure

```
urapi/
├── main.go                    # Entry point
├── cmd/
│   ├── root.go               # Cobra root command
│   └── server.go             # Server subcommand
├── internal/
│   ├── server/
│   │   ├── server.go         # HTTP server and handlers
│   │   └── server_test.go    # Server tests
│   └── storage/
│       ├── storage.go        # File-based resource storage
│       └── storage_test.go   # Storage tests
└── data/                     # Default storage directory (created at runtime)
```

## Commands

```bash
# Build
go build ./...

# Run server
go run . server --addr :8080 --storage ./data

# Format code
go fmt ./...

# Lint/vet
go vet ./...

# Run tests
go test ./...

# Run tests with verbose output
go test -v ./...
```

## Configuration

The server accepts these flags:

- `--addr, -a`: Address to listen on (default: `:8080`)
- `--storage, -s`: Path to store resources (default: `./data`)

## API Endpoints

- `GET /up` - Health check endpoint
- `PUT /{path}` - Store a resource at the given path

## Issue Tracking with bd (beads)

**IMPORTANT**: This project uses **bd (beads)** for ALL issue tracking. Do NOT use markdown TODOs, task lists, or other tracking methods.

### Why bd?

- Dependency-aware: Track blockers and relationships between issues
- Git-friendly: Auto-syncs to JSONL for version control
- Agent-optimized: JSON output, ready work detection, discovered-from links
- Prevents duplicate tracking systems and confusion

### Quick Start

**Check for ready work:**

```bash
bd ready --json
```

**Create new issues:**

```bash
bd create "Issue title" -t bug|feature|task -p 0-4 --json
bd create "Issue title" -p 1 --deps discovered-from:bd-123 --json
```

**Claim and update:**

```bash
bd update bd-42 --status in_progress --json
bd update bd-42 --priority 1 --json
```

**Complete work:**

```bash
bd close bd-42 --reason "Completed" --json
```

### Issue Types

- `bug` - Something broken
- `feature` - New functionality
- `task` - Work item (tests, docs, refactoring)
- `epic` - Large feature with subtasks
- `chore` - Maintenance (dependencies, tooling)

### Priorities

- `0` - Critical (security, data loss, broken builds)
- `1` - High (major features, important bugs)
- `2` - Medium (default, nice-to-have)
- `3` - Low (polish, optimization)
- `4` - Backlog (future ideas)

### Workflow for AI Agents

1. **Check ready work**: `bd ready` shows unblocked issues
2. **Claim your task**: `bd update <id> --status in_progress`
3. **Work on it**: Implement, test, document
4. **Discover new work?** Create linked issue:

- `bd create "Found bug" -p 1 --deps discovered-from:<parent-id>`

5. **Complete**: `bd close <id> --reason "Done"`
6. **Commit together**: Always commit the `.beads/issues.jsonl` file together with the code changes so issue state stays in sync with code state

### Auto-Sync

bd automatically syncs with git:

- Exports to `.beads/issues.jsonl` after changes (5s debounce)
- Imports from JSONL when newer (e.g., after `git pull`)
- No manual export/import needed!

### Important Rules

- ✅ Use bd for ALL task tracking
- ✅ Always use `--json` flag for programmatic use
- ✅ Link discovered work with `discovered-from` dependencies
- ✅ Check `bd ready` before asking "what should I work on?"
- ✅ Store AI planning docs in `history/` directory
- ❌ Do NOT create markdown TODO lists
- ❌ Do NOT use external issue trackers
- ❌ Do NOT duplicate tracking systems
- ❌ Do NOT clutter repo root with planning documents

For more details, see README.md and QUICKSTART.md.
