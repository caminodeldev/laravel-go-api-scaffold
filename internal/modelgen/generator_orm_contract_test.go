package modelgen

import (
	"strings"
	"testing"
)

func TestORMCustomPrimaryKey(t *testing.T) {
	in := []byte(`{"schema":"core","name":"units","columns":[{"name":"id_unit","udt_name":"int8"},{"name":"name","udt_name":"text"}],"constraints":[{"name":"pk","type":"p","columns":["id_unit"]}]}`)
	out, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "db:\"id_unit\"") || strings.Contains(s, "IDUnit int64") || !strings.Contains(s, "\n\tID ") {
		t.Fatalf("incorrect PK: %s", s)
	}
}
func TestORMCollision(t *testing.T) {
	in := []byte(`{"schema":"core","name":"units","columns":[{"name":"id_unit","udt_name":"int8"},{"name":"id","udt_name":"text"}],"constraints":[{"name":"pk","type":"p","columns":["id_unit"]}]}`)
	out, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "IDColumn") || !strings.Contains(s, "db:\"id_unit\"") || !strings.Contains(s, "db:\"id\"") {
		t.Fatalf("collision: %s", s)
	}
}
func TestORMCompositePreserved(t *testing.T) {
	in := []byte(`{"schema":"core","name":"user_roles","columns":[{"name":"id_user","udt_name":"int8"},{"name":"id_role","udt_name":"int8"}],"constraints":[{"name":"pk","type":"p","columns":["id_user","id_role"]}]}`)
	out, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if strings.Contains(s, "\n\tID ") || !strings.Contains(s, "IDUser") || !strings.Contains(s, "IDRole") {
		t.Fatalf("composite altered: %s", s)
	}
}
