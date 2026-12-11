package dtogen

import (
	"strings"
	"testing"
)

const fixture = "package models\nimport \"time\"\ntype User struct { ID int64 `json:\"id\"`; Name string `json:\"name\"`; DeletedAt *time.Time `json:\"deleted_at\"`; PasswordHash string `json:\"password_hash\"`; Roles []Role `json:\"-\" model:\"belongs_to_many\"` }\ntype Role struct {ID int64}\n"

func TestExplicitProjection(t *testing.T) {
	out, err := Generate([]byte(fixture), Options{Model: "User", Fields: []string{"ID", "Name", "DeletedAt"}})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, x := range []string{"type UserResource struct", "type UserInput struct", "ID        int64", "Name *string", "DeletedAt *time.Time"} {
		if !strings.Contains(s, x) {
			t.Fatalf("missing %q in %s", x, s)
		}
	}
	if strings.Contains(s, "PasswordHash") || strings.Contains(s, "Roles") {
		t.Fatal("data leakage")
	}
	if strings.Contains(s, "ID *int64") || strings.Contains(s, "DeletedAt **time.Time") {
		t.Fatal("managed field or double pointer")
	}
}
func TestRejectUnsafe(t *testing.T) {
	for _, fields := range [][]string{nil, {"PasswordHash"}, {"Roles"}, {"Missing"}, {"Name", "Name"}} {
		if _, err := Generate([]byte(fixture), Options{Model: "User", Fields: fields}); err == nil {
			t.Fatalf("expected failure %v", fields)
		}
	}
}
func TestDeterministic(t *testing.T) {
	a, e := Generate([]byte(fixture), Options{Model: "User", Fields: []string{"Name", "ID"}})
	if e != nil {
		t.Fatal(e)
	}
	b, e := Generate([]byte(fixture), Options{Model: "User", Fields: []string{"ID", "Name"}})
	if e != nil {
		t.Fatal(e)
	}
	if string(a) != string(b) {
		t.Fatal("nondeterministic")
	}
}
