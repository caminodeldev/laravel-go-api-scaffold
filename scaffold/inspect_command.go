package scaffold

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/caminodeldev/laravel-go-api-scaffold/internal/schema"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"go.laravel.com/console"
)

// InspectCommand is an opt-in Laravel Go command. The host application
// registers &scaffold.InspectCommand{} in its []laravel.Command slice.
type InspectCommand struct{}

func (*InspectCommand) Name() string        { return "scaffold:inspect" }
func (*InspectCommand) Description() string { return "Inspect PostgreSQL table metadata (read-only)" }
func (*InspectCommand) Run(ctx context.Context, c *console.Console) error {
	// The first version uses an explicit environment variable to avoid
	// assuming undocumented Laravel Go DB connection APIs.
	qualified := strings.TrimSpace(os.Getenv("SCAFFOLD_TABLE"))
	if qualified == "" {
		return fmt.Errorf("SCAFFOLD_TABLE required (example: core.units)")
	}
	if _, _, err := schema.ParseTable(qualified); err != nil {
		return err
	}
	raw := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if raw == "" {
		return fmt.Errorf("DATABASE_URL required")
	}
	cfg, err := pgx.ParseConfig(raw)
	if err != nil {
		return fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	// Force read-only on every connection opened by this command.
	cfg.RuntimeParams["default_transaction_read_only"] = "on"
	db := stdlib.OpenDB(*cfg)
	defer db.Close()
	db.SetMaxOpenConns(1)
	var readonly string
	if err := db.QueryRowContext(ctx, "SHOW default_transaction_read_only").Scan(&readonly); err != nil {
		return fmt.Errorf("read-only verification: %w", err)
	}
	if readonly != "on" {
		return fmt.Errorf("read-only session not enabled")
	}
	table, err := schema.Inspect(ctx, db, qualified)
	if err != nil {
		return fmt.Errorf("inspect %s: %w", qualified, err)
	}
	out, err := json.MarshalIndent(table, "", "  ")
	if err != nil {
		return err
	}
	c.Line(string(out))
	return nil
}
