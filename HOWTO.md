# HOWTO: Build & Run AppIt Binaries

AppIt uses native ecosystem tooling during the MVP phase (Go workspace `go.work` with per-module `go.mod`/`go.sum`, no `Makefile` or `BUILD.bazel`).

## Prerequisites

- **Go 1.24+** (verified on `go1.27.5 darwin/arm64`)

## Binaries Overview

| Binary | Module Path | Description |
| :--- | :--- | :--- |
| `appit-kernel` | `./kernel` | Core Agent Harness and HTTP REST/SSE server |
| `appit-web` | `./web/server` | Standalone Go HTTP server for the Responsive Web App |
| `appit-cli` | `./cli/go` | Go CLI client for terminal workflows and Vibe Coding tools |

## Build

Run from the repository root (`/Users/wuxi/Projects/AppIt/repo`). Build outputs go to `bin/` (gitignored).

### Build each binary individually

```bash
mkdir -p bin

go build -o bin/appit-kernel ./kernel
go build -o bin/appit-web ./web/server
go build -o bin/appit-cli ./cli/go
```

### Build all binaries

```bash
mkdir -p bin && \
  go build -o bin/appit-kernel ./kernel && \
  go build -o bin/appit-web ./web/server && \
  go build -o bin/appit-cli ./cli/go
```

### Build from inside a module directory

Each Go module has its own `go.mod` and can be built standalone:

```bash
cd kernel && go build -o ../bin/appit-kernel .
```

## Run

```bash
./bin/appit-kernel
./bin/appit-web
./bin/appit-cli
```

## Workspace Sync & Tests

```bash
go work sync
go list ./pkg/go/... ./kernel/... ./web/server/... ./cli/go/...
go test ./pkg/go/... ./kernel/... ./web/server/... ./cli/go/...
```

## Maintaining This Guide (Adding a Binary, Tests, or Feature)

Whenever code changes introduce or update a **binary**, **test suite / test command**, or **new user-facing feature / CLI command / server flag**, update this file in the same CL:

1. If a new Go module is added, register its path in `go.work`.
2. Update **Binaries Overview** with any new binary name, module path, and one-line description.
3. Update **Build**, **Run**, and **Workspace Sync & Tests** with the exact build, test, and usage commands/flags.
4. Verify any newly added or modified commands before committing.
