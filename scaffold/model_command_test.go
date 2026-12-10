package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelDestination(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	if err := os.Mkdir("models", 0755); err != nil {
		t.Fatal(err)
	}
	resolvedDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := modelDestination("models", "units")
	if err != nil || got != filepath.Join(resolvedDir, "models", "units.go") {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, invalid := range []string{"../outside", "/tmp", "missing"} {
		if _, err := modelDestination(invalid, "units"); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
	if err := os.Symlink("models", "linked"); err == nil {
		if _, err := modelDestination("linked", "units"); err == nil {
			t.Error("accepted symlink")
		}
	}
}
func TestCreateModelFileNoOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unit.go")
	if err := createModelFile(path, []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := createModelFile(path, []byte("second")); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("expected ErrExist, got %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "first" {
		t.Fatalf("overwritten: %q, %v", data, err)
	}
}
func TestModelCommandInterface(t *testing.T) {
	cmd := &ModelCommand{}
	if cmd.Name() != "scaffold:model" || !strings.Contains(cmd.Description(), "model") {
		t.Fatal("command metadata")
	}
	if args := cmd.Arguments(); len(args) != 1 || !args[0].Required {
		t.Fatal("required table argument")
	}
}
