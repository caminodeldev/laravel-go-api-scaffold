package modelgen

import (
	"go/parser"
	"go/token"
	"regexp"
	"strings"
	"testing"
)

func TestGenerateUnit(t *testing.T) {
	input := `{"schema":"core","name":"units","columns":[{"name":"id","udt_name":"int4","nullable":false},{"name":"id_parent_unit","udt_name":"int4","nullable":true},{"name":"name","udt_name":"varchar","nullable":false},{"name":"created_at","udt_name":"timestamp","nullable":true}]}`
	out, err := Generate([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	normalized := regexp.MustCompile(`\s+`).ReplaceAllString(string(out), " ")
	for _, want := range []string{"type Unit struct", "ID int64", "IDParentUnit *int64", "CreatedAt *time.Time", `return "core.units"`} {
		if !strings.Contains(normalized, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "unit.go", out, 0); err != nil {
		t.Fatal(err)
	}
}
func TestUserTypes(t *testing.T) {
	input := `{"schema":"core","name":"users","columns":[{"name":"id","udt_name":"uuid"},{"name":"mfa_enabled","udt_name":"bool","nullable":true},{"name":"last_login_at","udt_name":"timestamptz","nullable":true}]}`
	out, err := Generate([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	normalized := regexp.MustCompile(`\s+`).ReplaceAllString(string(out), " ")
	for _, want := range []string{"type User struct", "ID string", "MFAEnabled *bool", "LastLoginAt *time.Time"} {
		if !strings.Contains(normalized, want) {
			t.Errorf("missing %q", want)
		}
	}
}
func TestUnsupportedTypeFailsClosed(t *testing.T) {
	_, err := Generate([]byte(`{"schema":"core","name":"users","columns":[{"name":"payload","udt_name":"jsonb"}]}`))
	if err == nil {
		t.Fatal("expected unsupported type error")
	}
}
