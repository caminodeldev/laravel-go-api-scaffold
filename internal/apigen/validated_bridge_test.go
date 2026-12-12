package apigen

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
)

func TestValidatedBridge(t *testing.T) {
	src, err := GenerateValidatedMutationBridge([]byte(mutationFixture), "example.com/app", []string{"name"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "bridge.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{"ValidateCreate()", "ValidatePatch()", "CreateRegion(ctx", "UpdateRegion(ctx", "resources.RegionInput", "json.RawMessage(\"null\")", "ErrUnauthorized"} {
		if !bytes.Contains(src, []byte(x)) {
			t.Fatalf("missing %q", x)
		}
	}
	if bytes.Contains(src, []byte("route.Post(")) {
		t.Fatal("implicit route")
	}
}
func TestValidatedBridgeRejectsUnsafe(t *testing.T) {
	for _, fields := range [][]string{nil, {"password_hash"}, {"deleted_at"}, {"id"}, {"name", "name"}, {"nonexistent"}} {
		if _, err := GenerateValidatedMutationBridge([]byte(mutationFixture), "example.com/app", fields); err == nil {
			t.Fatalf("accepted %v", fields)
		}
	}
}
func TestValidatedBridgeDeterministic(t *testing.T) {
	a, e := GenerateValidatedMutationBridge([]byte(mutationFixture), "example.com/app", []string{"name"})
	if e != nil {
		t.Fatal(e)
	}
	b, e := GenerateValidatedMutationBridge([]byte(mutationFixture), "example.com/app", []string{"name"})
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("nondeterministic")
	}
}
