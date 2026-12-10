package apigen

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const mutationFixture = `{"schema":"core","name":"regions","columns":[{"name":"id"},{"name":"name"},{"name":"password_hash"},{"name":"deleted_at"}],"constraints":[{"type":"p","columns":["id"]}]}`

func TestMutationServiceRequiresExplicitAllowlist(t *testing.T) {
	for _, fields := range [][]string{nil, {}, {"id"}, {"password_hash"}, {"deleted_at"}, {"fake"}, {"name", "name"}} {
		if _, err := GenerateMutationService([]byte(mutationFixture), fields); err == nil {
			t.Fatalf("unsafe allowlist accepted: %v", fields)
		}
	}
}
func TestMutationServiceContainsMandatorySecurity(t *testing.T) {
	src, err := GenerateMutationService([]byte(mutationFixture), []string{"name"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "mutations.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	code := string(src)
	for _, want := range []string{"func CreateRegion(", "func UpdateRegion(", "func DeleteRegion(", "Authorize(ctx,", "validateRegionPayload(", `"name": {}`, "ErrUnauthorized"} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %q in generated service", want)
		}
	}
	for _, forbidden := range []string{`"password_hash": {}`, `"deleted_at": {}`, "web.Get(", "web.Post("} {
		if strings.Contains(code, forbidden) {
			t.Fatalf("forbidden output: %s", forbidden)
		}
	}
}
func TestMutationServiceRejectsCompositeKeys(t *testing.T) {
	fixture := `{"schema":"core","name":"user_roles","columns":[{"name":"id_user"},{"name":"id_role"}],"constraints":[{"type":"p","columns":["id_user","id_role"]}]}`
	if _, err := GenerateMutationService([]byte(fixture), []string{"id_role"}); err == nil {
		t.Fatal("composite PK must be rejected")
	}
}
func TestMutationServiceDeterministic(t *testing.T) {
	a, e1 := GenerateMutationService([]byte(mutationFixture), []string{"name"})
	b, e2 := GenerateMutationService([]byte(mutationFixture), []string{"name"})
	if e1 != nil || e2 != nil || string(a) != string(b) {
		t.Fatal("nondeterministic generation")
	}
}
