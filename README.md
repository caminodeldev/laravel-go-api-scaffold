# Laravel Go API Scaffold

**Language:** **English** · [Español](README.es.md)

## Install in an existing Laravel Go application

This project supplies standalone code-generation CLIs and optional library-level integration; it does not automatically install Laravel Go routes, models, or commands. Tested with Go 1.27 and `go.laravel.com v0.2.0`.

From a terminal, install the four CLI tools at the released version:

> **Release note:** The `go install ...@v0.1.2` commands below are for the next release. They will work only after `v0.1.2` is tagged and pushed. Until then, build the CLI locally from source; `v0.1.1` remains the latest published release.

```bash
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-inspect@v0.1.2
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-modelgen@v0.1.2
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-dtogen@v0.1.2
go install github.com/caminodeldev/laravel-go-api-scaffold/cmd/scaffold-apigen@v0.1.2
```

The binaries are installed to `GOBIN`, if configured, or `$(go env GOPATH)/bin`. Add that directory to your `PATH`. These executables can generate files for your existing Laravel Go application without modifying its `go.mod`.

For the optional Go library integration **after `v0.1.2` is published**, run the following from the root of your Laravel Go project (where its `go.mod` lives):

```bash
go get github.com/caminodeldev/laravel-go-api-scaffold@v0.1.2
```

Import `github.com/caminodeldev/laravel-go-api-scaffold/scaffold`, then explicitly wire `scaffold.InspectCommand` and/or `scaffold.ModelCommand` into your application's command registration. **`go get` alone does not register CLI commands or API routes.** See the workflow below for schema inspection and code generation.


Code generators for building PostgreSQL-backed APIs with [Laravel Go](https://go.laravel.com/). This repository provides standalone Go commands and a small Laravel Go command integration. It generates source code for review and integration into your application; it is **not** a running API server, authentication system, or complete application template.

**Version:** `v0.1.2` release candidate (not yet published). **Compatibility tested:** Go 1.27 and `go.laravel.com v0.2.0`.

## Requirements

- Go 1.27 or later, with access to module dependencies.
- PostgreSQL for live schema inspection.
- A Laravel Go application when integrating generated handlers/adapters or Laravel commands.

## Development and build

```sh
go test ./...
go build ./...
```

Install the standalone commands from a checked-out copy:

```sh
go install ./cmd/scaffold-inspect ./cmd/scaffold-modelgen ./cmd/scaffold-dtogen ./cmd/scaffold-apigen
```

Or run them from the repository with `go run ./cmd/<command>`.

## Standalone commands

### Inspect PostgreSQL

```sh
# DATABASE_URL must be supplied securely via the environment.
# Use a dedicated database role and a session with transaction_read_only=on.
go run ./cmd/scaffold-inspect --table public.users > users.json
```

The inspector refuses sessions where `SHOW transaction_read_only` is not `on`. It reads schema metadata rather than table records. Do not place credentials in CLI arguments, commit them, or log them.

### Generate a model

```sh
go run ./cmd/scaffold-modelgen --input users.json > user_model.go
```

Options: `--schema-prefix`, `--catalog <path-to-inspector-json-array>` for additional relation metadata, and `--soft-delete` for nullable `deleted_at` timestamp support. `--input -` reads JSON from standard input.

### Generate DTOs

```sh
go run ./cmd/scaffold-dtogen \
  --model-file user_model.go --model User --fields id,email \
  --package resources > user_resource.go
```

`--model-file`, `--model`, and `--fields` are required. Optional `--rules <json-file>` enables validated tri-state inputs. The explicit field allowlist is intentional.

### Generate API code

```sh
go run ./cmd/scaffold-apigen \
  --input users.json --app-module example.com/myapp \
  --resource-handlers --resource-fields id,email \
  --filter-fields email --sort-fields id > user_handlers.go
```

The API generator also exposes opt-in, mutually exclusive modes: `--route-hint`, `--mutation-service`, `--orm-store`, `--validated-bridge`, `--http-mutations`, and `--laravel-http-adapter`. Mutation-related modes use `--write-fields` as an explicit allowlist. Generated output requires review and integration into the target application's modules, routes, authentication, authorization, and database configuration. The Laravel HTTP adapter targets Laravel Go `v0.2.0`.

Use `go run ./cmd/scaffold-apigen -h` (or the other commands with `-h`) for the full current flag list. Most generators print source code to stdout and do not write application files automatically.

## Laravel Go integration

The `scaffold` package includes `InspectCommand` and `ModelCommand` for integration into a Laravel Go application. These are library-level commands, not automatically installed CLI subcommands in another application. Inspect command behavior includes read-only session safeguards. Integrate and register them explicitly in the target app.

## Safety and scope

- Schema inspection is read-only; use least-privilege PostgreSQL credentials.
- Generated code is not deployed or registered automatically.
- Field allowlists and application authorization must be reviewed before exposing endpoints.
- Mutation generation is opt-in. The consuming application is responsible for authentication, authorization, migrations, secrets, deployment, and operational controls.
- This release does not claim automatic OpenAPI generation, automatic write idempotency, or a complete generated consumer test suite. Tables without a supported simple primary key cannot use every generated ORM/API operation; composite foreign keys are not mapped into simple relations. Soft-delete helpers require a nullable `deleted_at` timestamp and are opt-in. `Delete` behavior must be reviewed in the consuming application: it is not automatically guaranteed to be a soft delete.

## Testing

```sh
go test -count=1 ./...
go test -race ./...
go vet ./...
go build ./...
```

The PostgreSQL inspector integration test is opt-in via `SIIP_RUN_PG_INSPECTOR_INTEGRATION=1` and requires a dedicated laboratory environment. **Do not enable it against production**: it creates and removes test tables. It currently assumes the local laboratory address and database/role configuration defined in `internal/schema/inspector_postgres_integration_test.go`.

## License

MIT. See [LICENSE](LICENSE).


## Changes planned for v0.1.2 (unpublished)

The latest published version remains `v0.1.1` until the `v0.1.2` tag is pushed.
The **v0.1.2 release candidate** separates read and write field policies, preserving the existing `deleted_at` exclusion.
`scaffold-apigen --resource-fields` accepts PostgreSQL column names
(e.g. `id,name,created_at,updated_at`) whereas `scaffold-dtogen --fields`
requires exported Go struct field names (e.g. `ID,Name,CreatedAt,UpdatedAt`).
Created/updated timestamps may appear in an explicitly allowlisted GET response; `deleted_at` remains hidden,
but remain forbidden in generic writes. Passwords, secrets and tokens are never
allowed in generated GET resources. No routes are automatically registered.

For local unreleased changes, build CLIs from the checked-out repository
(e.g. `go build -o /tmp/scaffold-apigen ./cmd/scaffold-apigen`) and run
`go test -count=1 ./...`. Do **not** run `go install ...@v0.1.2` until that tag is published.

### Local Go modules (v0.1.2)

`--app-module app` is supported for projects with `module app` in `go.mod`. A single-segment Go module is accepted; unsafe segments and path traversal remain rejected. This behavior is included in the `v0.1.2` candidate; it is not available in the published `v0.1.1` tag.
