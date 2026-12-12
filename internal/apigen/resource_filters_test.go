package apigen

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
)

func TestResourceFiltersGeneratedContract(t *testing.T) {
	src, err := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"}, "name")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "handlers.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"case \"filter[name]\":", "query.Where(\"name\", \"=\", values[0])", "invalid filter", "ForPage(page, perPage)", "projectRegion"} {
		if !bytes.Contains(src, []byte(v)) {
			t.Fatalf("missing %s", v)
		}
	}
	for _, v := range []string{"password_hash", "route.Get(", "web.JSON(rows)"} {
		if bytes.Contains(src, []byte(v)) {
			t.Fatalf("unsafe %s", v)
		}
	}
}
func TestResourceFiltersFailClosed(t *testing.T) {
	for _, fields := range [][]string{{"password_hash"}, {"deleted_at"}, {"unknown"}, {"name", "name"}, {"bad-field"}, {""}} {
		if _, err := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"}, fields...); err == nil {
			t.Fatalf("accepted %v", fields)
		}
	}
	src, err := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(src, []byte("query.Where(")) {
		t.Fatal("implicit filters enabled")
	}
}
