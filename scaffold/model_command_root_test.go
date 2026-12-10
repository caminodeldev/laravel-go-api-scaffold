package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestGEN02D3C2RootedDirectorySwap(t *testing.T) {
	base := t.TempDir()
	inside := filepath.Join(base, "inside")
	moved := filepath.Join(base, "moved")
	outside := filepath.Join(base, "outside")
	for _, p := range []string{inside, outside} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(base); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	// Test the anchored helper with a swapped directory while its cwd root is open.
	anchor, err := os.OpenRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	defer anchor.Close()
	if err := os.Rename(inside, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, inside); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	_, err = anchor.OpenRoot("inside")
	if err == nil {
		t.Fatal("accepted symlink to directory outside cwd root")
	}
	if err := createModelFileUnderRoot("inside", "units.go", []byte("safe")); err == nil {
		t.Fatal("accepted outside target")
	}
	if _, err := os.Stat(filepath.Join(outside, "units.go")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("outside file created: %v", err)
	}
	if err := createModelFileUnderRoot("moved", "units.go", []byte("safe")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(moved, "units.go"))
	if err != nil || string(got) != "safe" {
		t.Fatalf("file contents: %q, %v", got, err)
	}
}

func TestGEN02D3C2PublishNoOverwriteAndNoStages(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := createModelFileInRoot(root, "users.go", []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := createModelFileInRoot(root, "users.go", []byte("second")); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("expected ErrExist, got %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "users.go"))
	if err != nil || string(data) != "first" {
		t.Fatalf("overwritten: %s: %v", data, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "users.go" {
		t.Fatalf("unexpected staging residue: %v", entries)
	}
}

func TestGEN02D3C2CleanupPreservesForeignReplacement(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	f, err := root.OpenFile(".stage", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	original, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, ".stage")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".stage"), []byte("FOREIGN"), 0600); err != nil {
		t.Fatal(err)
	}
	err = removeStageIfSame(root, ".stage", original)
	if err == nil || !strings.Contains(err.Error(), "identity changed") {
		t.Fatalf("expected identity error, got %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, ".stage"))
	if err != nil || string(got) != "FOREIGN" {
		t.Fatalf("foreign file lost: %s %v", got, err)
	}
}

// TestGEN02D3E1PublishedModelPermissions prevents a regression where
// the private 0600 staging mode leaks into the published model.
func TestGEN02D3E1PublishedModelPermissions(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := createModelFileInRoot(root, "model.go", []byte("package models\n")); err != nil {
		t.Fatal(err)
	}
	info, err := root.Stat("model.go")
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0644 {
		t.Fatalf("published model mode = %04o, want 0644", got)
	}
}

// TestGEN02D3E2RestrictiveUmask verifies generated permissions under umask 0077
// in a subprocess; the parent test process umask is never changed.
func TestGEN02D3E2RestrictiveUmask(t *testing.T) {
	if os.Getenv("GEN02D3E2_CHILD") == "1" {
		syscall.Umask(0077)
		root, err := os.OpenRoot(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		if err := createModelFileInRoot(root, "model.go", []byte("package models\n")); err != nil {
			t.Fatal(err)
		}
		info, err := root.Stat("model.go")
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0600 {
			t.Fatalf("mode = %04o, want 0600", got)
		}
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestGEN02D3E2RestrictiveUmask$", "-test.count=1")
	cmd.Env = append(os.Environ(), "GEN02D3E2_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("umask subprocess failed: %v; output: %s", err, out)
	}
}
