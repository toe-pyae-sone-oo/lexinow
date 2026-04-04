# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build
go build -o bin/server ./cmd/server

# Run
./bin/server

# Run directly
go run ./cmd/server

# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/modules/dictionary/

# Regenerate Wire dependency injection (after modifying wire.go or providers.go)
wire ./cmd/server

# Tidy dependencies
go mod tidy
```

## Architecture

The app is a dictionary REST API. Requests flow through: **Gin router → middleware pipeline → service handler → module → data mapper (DM) → GORM/MySQL**.

### Layers

- **`cmd/server/`** — Entry point. `wire.go` defines the dependency graph (build tag `wireinject`); `wire_gen.go` is generated and is what actually runs. `providers.go` holds hardcoded config (DB credentials, server address).

- **`internal/server/`** — Gin routing and middleware. `provideHandler` in `server.go` is the adapter that binds request structs, applies the middleware chain, and maps errors to HTTP responses.

- **`internal/service/`** — HTTP handler logic. `Handler` implements all endpoint logic. Each endpoint has its own `Request`/`Response` struct. The `validation/` sub-package provides chainable validators used to validate incoming requests before hitting business logic.

- **`internal/modules/`** — Business logic. `dictionary` and `account` modules depend on DM interfaces, not concrete types — this is where Wire binds concrete DMs to interfaces.

- **`internal/dataaccess/db/`** — Data access. `dm/` contains data mappers (repository pattern). `models/` contains GORM models. Two separate databases: `dictionary_db` (words/definitions) and `account_db` (user accounts).

- **`internal/errz/`** — Custom error type. Errors carry a `Code` (SYSTEM, PARAM, PANIC), a message, and a `details map[string]string` for field-level errors. `errz.Merge()` combines multiple errors. The `api` package maps error codes to HTTP statuses (PARAM → 400, SYSTEM/PANIC → 500).

### Adding a new endpoint

1. Add `Request`/`Response` structs in `internal/service/`
2. Add the method to the `Handler` interface in `internal/server/handler.go`
3. Implement the method on `*service.Handler`
4. Register the route in `internal/server/server.go`
5. Run `wire ./cmd/server` to regenerate if new providers are needed

### Wire / dependency injection

`wire.go` is the source of truth for the DI graph. After any change to it or `providers.go`, regenerate with `wire ./cmd/server`. Never manually edit `wire_gen.go`.

### Error handling

Always use `errz.New(errz.CodeParam, "message")` for validation/input errors and `errz.New(errz.CodeSystem, "message")` for internal errors. Use `.With("field", "detail")` to attach field-level detail. Use `errz.Merge()` to combine multiple validation errors before returning.
