package scaffold

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/caminodeldev/laravel-go-api-scaffold/internal/modelgen"
	"github.com/caminodeldev/laravel-go-api-scaffold/internal/schema"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"go.laravel.com"
	"go.laravel.com/console"
)

// ModelCommand generates a Laravel Go model using read-only PostgreSQL introspection.
// Register &scaffold.ModelCommand{} in the host application's []laravel.Command.
type ModelCommand struct {
	dryRun       bool
	schemaPrefix bool
	output       string
}

func (*ModelCommand) Name() string { return "scaffold:model" }
func (*ModelCommand) Description() string {
	return "Generate a Go model from a PostgreSQL table (never overwrite)"
}
func (*ModelCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "TABLE", Description: "Qualified table (schema.table)", Required: true}}
}
func (m *ModelCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&m.dryRun, "dry-run", false, "Print generated Go code without writing a file")
	flags.StringVar(&m.output, "output", "models", "Existing relative destination directory")
	flags.BoolVar(&m.schemaPrefix, "schema-prefix", false, "Prefix model and relation names with PostgreSQL schema")
}
func (m *ModelCommand) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) != 1 {
		return fmt.Errorf("expected one TABLE argument (schema.table)")
	}
	qualified := c.Args[0]
	_, name, err := schema.ParseTable(qualified)
	if err != nil {
		return err
	}
	raw := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if raw == "" {
		return fmt.Errorf("DATABASE_URL required")
	}
	cfg, err := pgx.ParseConfig(raw)
	if err != nil {
		return fmt.Errorf("invalid DATABASE_URL")
	} // never leak credentials
	if cfg.RuntimeParams == nil {
		cfg.RuntimeParams = map[string]string{}
	}
	cfg.RuntimeParams["default_transaction_read_only"] = "on"
	db := stdlib.OpenDB(*cfg)
	defer db.Close()
	db.SetMaxOpenConns(1)
	var readonly string
	if err := db.QueryRowContext(ctx, "SHOW default_transaction_read_only").Scan(&readonly); err != nil {
		return fmt.Errorf("read-only verification failed")
	}
	if readonly != "on" {
		return fmt.Errorf("read-only session not enabled")
	}
	table, err := schema.Inspect(ctx, db, qualified)
	if err != nil {
		return fmt.Errorf("inspection failed for %s: %w", qualified, err)
	}
	payload, err := json.Marshal(table)
	if err != nil {
		return err
	}
	generated, err := modelgen.GenerateWithOptions(payload, modelgen.Options{SchemaPrefix: m.schemaPrefix})
	if err != nil {
		return err
	}
	if m.dryRun {
		c.Line(string(generated))
		return nil
	}
	path, err := modelDestination(m.output, name)
	if err != nil {
		return err
	}
	if err := createModelFile(path, generated); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("model already exists: %s", path)
		}
		return fmt.Errorf("cannot write model %s: %w", path, err)
	}
	c.Success("Model created: " + path)
	return nil
}

// modelDestination restricts writes to an existing, non-symlinked directory
// inside the current working directory; no absolute paths or parent traversal.
func modelDestination(output, tableName string) (string, error) {
	if output == "" || filepath.IsAbs(output) {
		return "", fmt.Errorf("--output must be a relative directory")
	}
	clean := filepath.Clean(output)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("--output must stay inside the working directory")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", err
	}
	target := filepath.Join(root, clean)
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return "", fmt.Errorf("--output directory must already exist: %w", err)
	}
	if resolved != target {
		return "", fmt.Errorf("--output may not traverse symlinks")
	}
	info, err := os.Stat(target)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("--output is not a directory")
	}
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("--output outside working directory")
	}
	// ParseTable has already validated the SQL identifier.
	return filepath.Join(target, tableName+".go"), nil
}

func createModelFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		return errors.Join(writeErr, closeErr)
	}
	return nil
}
