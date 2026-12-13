package apigen

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
)

const nullableFixture = `{"schema":"core","name":"regions","columns":[{"name":"id","nullable":false},{"name":"name","nullable":false},{"name":"nickname","nullable":true},{"name":"password_hash","nullable":true}],"constraints":[{"type":"p","columns":["id"]}]}`

func TestNullableMutationService(t *testing.T) {
	src, err := GenerateMutationService([]byte(nullableFixture), []string{"name", "nickname"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "mutations.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{`var RegionNullable = map[string]struct{}{`, `"nickname": {}`, `RegionNullable[key]`, `Authorize(ctx, "update"`} {
		if !bytes.Contains(src, []byte(x)) {
			t.Fatalf("missing %q", x)
		}
	}
	if bytes.Contains(src, []byte(`"password_hash": {}`)) {
		t.Fatal("sensitive column included")
	}
}
func TestNullableORMStore(t *testing.T) {
	src, err := GenerateORMStore([]byte(nullableFixture), []string{"name", "nickname"}, "example.com/app")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "store.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{`RegionORMNullable`, `"nickname": {}`, `out[col] = nil`, `reflect.Ptr`, `s.Validate(ctx, "create", values)`, `s.Validate(txCtx, "update", values)`} {
		if !bytes.Contains(src, []byte(x)) {
			t.Fatalf("missing %q", x)
		}
	}
	if bytes.Contains(src, []byte(`"password_hash": {}`)) {
		t.Fatal("sensitive column included")
	}
}
func TestNullableRejectsNonWritable(t *testing.T) {
	for _, field := range []string{"id", "password_hash", "deleted_at", "missing"} {
		if _, err := GenerateMutationService([]byte(nullableFixture), []string{field}); err == nil {
			t.Fatalf("accepted %q", field)
		}
	}
}
func TestNullableDeterminism(t *testing.T) {
	a, e := GenerateORMStore([]byte(nullableFixture), []string{"name", "nickname"}, "example.com/app")
	if e != nil {
		t.Fatal(e)
	}
	b, e := GenerateORMStore([]byte(nullableFixture), []string{"name", "nickname"}, "example.com/app")
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("nondeterministic")
	}
}
