package scaffold

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/console"
)

func TestGEN02D3D3MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	cmd := &ModelCommand{dryRun: true}
	c := &console.Console{Args: []string{"core.users"}}
	err := cmd.Run(context.Background(), c)
	if err == nil || err.Error() != "DATABASE_URL required" {
		t.Fatalf("expected missing DATABASE_URL error, got %v", err)
	}
}

func TestGEN02D3D3InvalidDatabaseURL(t *testing.T) {
	const invalid = "not-a-valid-postgres-url"
	t.Setenv("DATABASE_URL", invalid)
	cmd := &ModelCommand{dryRun: true}
	c := &console.Console{Args: []string{"core.users"}}
	err := cmd.Run(context.Background(), c)
	if err == nil || err.Error() != "invalid DATABASE_URL" {
		t.Fatalf("expected sanitized invalid DATABASE_URL error, got %v", err)
	}
	if strings.Contains(err.Error(), invalid) {
		t.Fatal("connection string leaked")
	}
}
