package apigen

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const good = `{"schema":"core","name":"person_profiles","columns":[{"name":"id_person","nullable":false},{"name":"name","nullable":true}],"constraints":[{"name":"pk","type":"p","columns":["id_person"]}]}`

func TestReadOnlyController(t *testing.T) {
	src, err := Generate([]byte(good), Options{AppModule: "example.com/app"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "handlers.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	s := string(src)
	for _, v := range []string{"func IndexPersonProfile", "func ShowPersonProfile", "model.Query[models.PersonProfile]", ".ForPage(1, 50)", ".Find(r, r.PathValue(\"person_profile\"))"} {
		if !strings.Contains(s, v) {
			t.Fatalf("missing %s: %s", v, s)
		}
	}
	for _, v := range []string{".Create(", ".Update(", ".Delete(", "func Store", "func Destroy", "route.Get("} {
		if strings.Contains(s, v) {
			t.Fatalf("unexpected unsafe operation %s", v)
		}
	}
	hint, err := RouteHint([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(hint, "protected.Get") || !strings.Contains(hint, "/api/v1/person_profiles/{person_profile}") {
		t.Fatal(hint)
	}
}
func TestRejectUnboundResources(t *testing.T) {
	for _, s := range []string{
		`{"schema":"core","name":"user_roles","columns":[{"name":"id_user"},{"name":"id_role"}],"constraints":[{"type":"p","columns":["id_user","id_role"]}]}`,
		`{"schema":"core","name":"events","columns":[{"name":"message"}]}`,
		`{"schema":"core","name":"units","columns":[{"name":"id","nullable":true}],"constraints":[{"type":"p","columns":["id"]}]}`,
	} {
		if _, err := Generate([]byte(s), Options{AppModule: "example.com/app"}); err == nil {
			t.Fatalf("unsafe table accepted: %s", s)
		}
	}
}
func TestRejectUnsafeApplicationModule(t *testing.T) {
	for _, m := range []string{"", "../evil", "example.com/app\"", "example.com/../x", "app"} {
		if _, err := Generate([]byte(good), Options{AppModule: m}); err == nil {
			t.Fatalf("bad module accepted %q", m)
		}
	}
}
func TestDeterministicOutput(t *testing.T) {
	a, e1 := Generate([]byte(good), Options{AppModule: "example.com/app"})
	b, e2 := Generate([]byte(good), Options{AppModule: "example.com/app"})
	if e1 != nil || e2 != nil || string(a) != string(b) {
		t.Fatal("nondeterministic")
	}
}
