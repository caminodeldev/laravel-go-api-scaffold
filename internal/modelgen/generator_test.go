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

func TestGEN02BRelationships(t *testing.T) {
	input := []byte(`{"schema":"core","name":"units","columns":[{"name":"id","udt_name":"int4"},{"name":"id_parent_unit","udt_name":"int4","nullable":true},{"name":"id_region","udt_name":"int4","nullable":true}],"constraints":[{"name":"units_pkey","type":"p","columns":["id"]},{"name":"units_parent_fkey","type":"f","columns":["id_parent_unit"],"references":{"schema":"core","table":"units","columns":["id"]}},{"name":"units_region_fkey","type":"f","columns":["id_region"],"references":{"schema":"core","table":"regions","columns":["id"]}}]}`)
	out, err := Generate(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ParentUnit *Unit", "Region *Region", "belongs_to,foreign_key=id_parent_unit,owner_key=id", "belongs_to,foreign_key=id_region,owner_key=id"} {
		if !strings.Contains(strings.Join(strings.Fields(string(out)), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestGEN02BCompositePrimaryKey(t *testing.T) {
	input := []byte(`{"schema":"core","name":"user_roles","columns":[{"name":"id_user","udt_name":"uuid"},{"name":"id_role","udt_name":"int4"}],"constraints":[{"name":"user_roles_pkey","type":"p","columns":["id_user","id_role"]},{"name":"user_roles_user_fkey","type":"f","columns":["id_user"],"references":{"schema":"core","table":"users","columns":["id"]}}]}`)
	out, err := Generate(input)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "\n\tID ") {
		t.Fatal("invented ID column")
	}
	if !strings.Contains(string(out), "belongs_to,foreign_key=id_user,owner_key=id") {
		t.Fatal("missing relation")
	}
}
