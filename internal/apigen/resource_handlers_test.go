package apigen

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const resourceFixture = `{"schema":"core","name":"regions","columns":[{"name":"id"},{"name":"name"},{"name":"password_hash"},{"name":"deleted_at"}],"constraints":[{"type":"p","columns":["id"]}]}`

func TestResourceHandlersProjection(t *testing.T) {
	src, err := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "handlers.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"projectRegion", "resources.RegionResource", "row.ID", "row.Name", "ForPage(page, perPage)", "func IndexRegion", "func ShowRegion"} {
		if !bytes.Contains(src, []byte(v)) {
			t.Fatalf("missing %q in %s", v, src)
		}
	}
	for _, v := range []string{"password_hash", "PasswordHash", "route.Get(", "route.Post("} {
		if bytes.Contains(src, []byte(v)) {
			t.Fatalf("unsafe %q", v)
		}
	}
}
func TestResourceHandlersRejectUnsafe(t *testing.T) {
	for _, fields := range [][]string{nil, {"password_hash"}, {"deleted_at"}, {"missing"}, {"name", "name"}, {"name", "bad-field"}} {
		if _, err := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, fields); err == nil {
			t.Fatalf("accepted %v", fields)
		}
	}
}
func TestResourceHandlersDeterministic(t *testing.T) {
	a, e := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"})
	if e != nil {
		t.Fatal(e)
	}
	b, e := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"})
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("nondeterministic")
	}
	if strings.Contains(string(a), "web.JSON(rows)") {
		t.Fatal("raw ORM leak")
	}
}
