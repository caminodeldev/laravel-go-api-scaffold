package apigen

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
)

func TestResourceSortAllowlist(t *testing.T) {
	src, err := GenerateResourceHandlersWithSort([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"}, []string{"name"}, []string{"name"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "handlers.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{`case "sort":`, `case "name":`, `case "-name":`, `query = query.OrderBy("name")`, `query = query.OrderByDesc("name")`, `invalid sort`, `query.Where("name", "=", values[0])`, `ForPage(page, perPage)`} {
		if !bytes.Contains(src, []byte(v)) {
			t.Fatalf("missing %s", v)
		}
	}
	for _, v := range []string{`route.Get(`, `web.JSON(rows)`, `password_hash`} {
		if bytes.Contains(src, []byte(v)) {
			t.Fatalf("unsafe %s", v)
		}
	}
}
func TestResourceSortFailClosed(t *testing.T) {
	for _, sorts := range [][]string{{"password_hash"}, {"deleted_at"}, {"unknown"}, {"name", "name"}, {"bad-field"}, {""}} {
		if _, err := GenerateResourceHandlersWithSort([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"}, nil, sorts); err == nil {
			t.Fatalf("accepted %v", sorts)
		}
	}
	src, err := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(src, []byte(`query.OrderBy(`)) || bytes.Contains(src, []byte(`query.OrderByDesc(`)) {
		t.Fatal("implicit sort enabled")
	}
}
