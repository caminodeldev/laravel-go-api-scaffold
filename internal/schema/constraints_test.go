package schema

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStructuredConstraintJSON(t *testing.T) {
	c := Constraint{
		Name: "user_roles_pkey", Type: "p", Definition: "PRIMARY KEY (id_user, id_role)",
		Columns: []string{"id_user", "id_role"},
	}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"columns":["id_user","id_role"]`) {
		t.Fatalf("missing ordered composite key: %s", b)
	}
	if strings.Contains(string(b), `"references"`) {
		t.Fatalf("unexpected reference: %s", b)
	}
}
func TestForeignKeyReferenceJSON(t *testing.T) {
	c := Constraint{Name: "units_id_parent_unit_fkey", Type: "f", Columns: []string{"id_parent_unit"}, References: &Reference{Schema: "core", Table: "units", Columns: []string{"id"}}}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"table":"units"`) {
		t.Fatalf("missing reference: %s", b)
	}
}
