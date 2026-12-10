package scaffold

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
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
	if err := createModelFileUnderRoot(m.output, name+".go", generated); err != nil {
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

// writeModelBytes rejects short writes even if a writer returns no error.
func writeModelBytes(w io.Writer, data []byte) error {
	n, err := w.Write(data)
	if err != nil {
		return err
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

// createModelFile preserves the original internal helper for isolated tests.
// Production writes use createModelFileUnderRoot to anchor the destination to cwd.
func createModelFile(path string, data []byte) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer root.Close()
	return createModelFileInRoot(root, filepath.Base(path), data)
}

// createModelFileUnderRoot prevents an output-directory swap from redirecting
// writes outside the original working directory, even after modelDestination.
func createModelFileUnderRoot(output, filename string, data []byte) error {
	cwdRoot, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer cwdRoot.Close()
	outputRoot, err := cwdRoot.OpenRoot(output)
	if err != nil {
		return fmt.Errorf("open --output securely: %w", err)
	}
	defer outputRoot.Close()
	return createModelFileInRoot(outputRoot, filename, data)
}

// removeStageIfSame only deletes a staging name when it still identifies our
// original file. This is a best-effort identity guard, not an atomic unlink.
func removeStageIfSame(root *os.Root, name string, created os.FileInfo) error {
	current, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !os.SameFile(created, current) {
		return fmt.Errorf("staging file identity changed; refusing cleanup: %s", name)
	}
	return root.Remove(name)
}

// effectiveModelMode uses an empty, uniquely named probe created with 0644
// to let the OS apply the process umask, without changing process-global umask.
// The probe never contains model data.
func effectiveModelMode(root *os.Root) (fs.FileMode, error) {
	for attempt := 0; attempt < 3; attempt++ {
		entropy := make([]byte, 16)
		if _, err := rand.Read(entropy); err != nil {
			return 0, err
		}
		name := ".scaffold-mode-" + hex.EncodeToString(entropy) + ".tmp"
		f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return 0, err
		}
		info, statErr := f.Stat()
		closeErr := f.Close()
		if statErr != nil {
			return 0, errors.Join(statErr, closeErr)
		}
		cleanErr := removeStageIfSame(root, name, info)
		if err := errors.Join(closeErr, cleanErr); err != nil {
			return 0, err
		}
		return info.Mode().Perm(), nil
	}
	return 0, fmt.Errorf("could not allocate unique mode probe")
}

// createModelFileInRoot writes to an unpredictable staging file first, and
// publishes via Root.Link: an existing destination is never overwritten.
// A staging cleanup race remains possible for a hostile writer with access to
// the same directory; the unpredictable name and identity guard mitigate it.
func createModelFileInRoot(root *os.Root, name string, data []byte) error {
	var f *os.File
	var stage string
	for attempt := 0; attempt < 3; attempt++ {
		entropy := make([]byte, 16)
		if _, err := rand.Read(entropy); err != nil {
			return fmt.Errorf("staging randomness: %w", err)
		}
		stage = ".scaffold-" + hex.EncodeToString(entropy) + ".tmp"
		var err error
		f, err = root.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("create staging file: %w", err)
		}
		break
	}
	if f == nil {
		return fmt.Errorf("could not allocate unique staging file")
	}
	created, statErr := f.Stat()
	if statErr != nil {
		_ = f.Close()
		return fmt.Errorf("stat staging file; cleanup omitted to avoid unsafe deletion: %w", statErr)
	}
	writeErr := writeModelBytes(f, data)
	// Preserve os.OpenFile(0644) semantics, including the process umask.
	var chmodErr error
	if writeErr == nil {
		var mode fs.FileMode
		mode, chmodErr = effectiveModelMode(root)
		if chmodErr == nil {
			chmodErr = f.Chmod(mode)
		}
	}
	closeErr := f.Close()
	if err := errors.Join(writeErr, chmodErr, closeErr); err != nil {
		if cleanErr := removeStageIfSame(root, stage, created); cleanErr != nil {
			return errors.Join(err, fmt.Errorf("staging cleanup: %w", cleanErr))
		}
		return err
	}
	if err := root.Link(stage, name); err != nil {
		if cleanErr := removeStageIfSame(root, stage, created); cleanErr != nil {
			return errors.Join(err, fmt.Errorf("staging cleanup: %w", cleanErr))
		}
		return err
	}
	if err := removeStageIfSame(root, stage, created); err != nil {
		return fmt.Errorf("model published but staging cleanup failed: %w", err)
	}
	return nil
}
