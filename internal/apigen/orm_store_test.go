package apigen

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const ormFixture = `{"schema":"core","name":"regions","columns":[{"name":"id"},{"name":"name"},{"name":"password_hash"}],"constraints":[{"type":"p","columns":["id"]}]}`

func TestORMStoreRequiresAllowlistAndModule(t *testing.T) {
	for _, tc := range []struct {
		fields []string
		module string
	}{
		{nil, "example.com/app"}, {[]string{"id"}, "example.com/app"},
		{[]string{"password_hash"}, "example.com/app"}, {[]string{"name"}, "../app"},
	} {
		if _, err := GenerateORMStore([]byte(ormFixture), tc.fields, tc.module); err == nil {
			t.Fatalf("unsafe configuration accepted: %+v", tc)
		}
	}
}
func TestORMStoreSafeDefaultsAndSyntax(t *testing.T) {
	out, err := GenerateORMStore([]byte(ormFixture), []string{"name"}, "example.com/app")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "orm_store.go", out, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	code := string(out)
	for _, text := range []string{"func (s RegionORMStore) Create", "model.Create(ctx, &row)", "db.Transaction(ctx, func(txCtx context.Context) error", "model.Find[models.Region](txCtx, key)", "model.Update(txCtx, &row, changes)", "model.Delete(txCtx, &row)", "!s.AllowCreate", "!s.AllowUpdate", "!s.AllowDelete", "s.Validate == nil", `"name": {}`} {
		if !strings.Contains(code, text) {
			t.Fatalf("missing %q", text)
		}
	}
	for _, text := range []string{`"password_hash": {}`, "route.Post(", "route.Delete("} {
		if strings.Contains(code, text) {
			t.Fatalf("unsafe output %q", text)
		}
	}
}
func TestORMStoreRejectCompositePK(t *testing.T) {
	in := `{"schema":"core","name":"user_roles","columns":[{"name":"id_user"},{"name":"id_role"}],"constraints":[{"type":"p","columns":["id_user","id_role"]}]}`
	if _, err := GenerateORMStore([]byte(in), []string{"id_user"}, "example.com/app"); err == nil {
		t.Fatal("composite key accepted")
	}
}
