# Laravel Go API Scaffold

Work-in-progress: PostgreSQL schema inspector and future Laravel Go model generator.

## Development

```sh
go test ./...
go run ./cmd/scaffold-inspect --table core.units
```

The inspector requires `DATABASE_URL` in the environment and refuses database sessions unless `transaction_read_only` is enabled. Use a dedicated read-only database role. It prints schema metadata, not table records. **No Laravel Go CLI integration or model generation is implemented yet.**

No Git commit or push is performed by the setup script.
