package apigen

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
)

func TestHTTPMutationController(t *testing.T) {
	src, err := GenerateHTTPMutationController([]byte(mutationFixture), "example.com/app", []string{"name"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "http_mutations.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"CreateRegionValidated", "UpdateRegionValidated", "Authenticated", "Status: 401", "Status: 201", "Status: 204", "Status: 500", "mutations.ErrUnauthorized", "db.IsNotFound(err)", "db.IsUniqueViolation(err)", "Status: 404", "Status: 409"} {
		if !bytes.Contains(src, []byte(v)) {
			t.Fatalf("missing %s", v)
		}
	}
	if bytes.Contains(src, []byte("route.Post(")) {
		t.Fatal("implicit route")
	}
}
func TestHTTPMutationControllerRejectsProtected(t *testing.T) {
	if _, err := GenerateHTTPMutationController([]byte(mutationFixture), "example.com/app", []string{"password_hash"}); err == nil {
		t.Fatal("accepted protected")
	}
}
