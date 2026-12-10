package modelgen

import (
	"encoding/json"
	"strings"
	"testing"
)

func gen02d2dFixture(schema, table string, relation bool) []byte {
	t := Table{Schema: schema, Name: table, Columns: []Column{{Name: "id", UDTName: "int4"}}}
	if relation {
		t.Columns = append(t.Columns, Column{Name: "id_user", UDTName: "int4"})
		t.Constraints = []Constraint{{Name: "fk_user", Type: "f", Columns: []string{"id_user"}, References: &Reference{Schema: "audit", Table: "users", Columns: []string{"id"}}}}
	}
	data, _ := json.Marshal(t)
	return data
}

func TestGEN02D2DIrregularNames(t *testing.T) {
	for _, tc := range []struct{ table, want string }{{"people", "Person"}, {"status", "Status"}, {"users", "User"}, {"units", "Unit"}, {"user_roles", "UserRole"}, {"role_permissions", "RolePermission"}} {
		out, err := Generate(gen02d2dFixture("core", tc.table, false))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), "type "+tc.want+" struct") {
			t.Errorf("%s: expected %s", tc.table, tc.want)
		}
	}
}

func TestGEN02D2DSchemaPrefix(t *testing.T) {
	for _, tc := range []struct{ schema, want string }{{"core", "CoreUser"}, {"audit", "AuditUser"}} {
		out, err := GenerateWithOptions(gen02d2dFixture(tc.schema, "users", false), Options{SchemaPrefix: true})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), "type "+tc.want+" struct") {
			t.Errorf("missing %s", tc.want)
		}
	}
	out, err := GenerateWithOptions(gen02d2dFixture("core", "roles", true), Options{SchemaPrefix: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "*AuditUser `") {
		t.Errorf("FK target not prefixed: %s", out)
	}
}

func TestGEN02D2DDefaultCompatibility(t *testing.T) {
	data := gen02d2dFixture("core", "users", false)
	a, err := Generate(data)
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateWithOptions(data, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatal("default behavior changed")
	}
}
