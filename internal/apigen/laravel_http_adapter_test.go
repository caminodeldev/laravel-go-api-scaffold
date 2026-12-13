package apigen

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
)

func TestLaravelHTTPAdapterGeneration(t *testing.T) {
	src, err := GenerateLaravelHTTPMutationAdapter([]byte(mutationFixture), "example.com/app", []string{"name"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), "laravel_http_adapter.go", src, parser.AllErrors); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"go.laravel.com/web", "web.Created(", "web.NoContent(", "Authenticate func(*web.Request) bool", "io.LimitReader(", "PathValue(\"id\")", "StatusUnauthorized", "StatusBadRequest", "StatusNotFound", "StatusConflict", "maxRegionMutationBody"} {
		if !bytes.Contains(src, []byte(part)) {
			t.Fatalf("missing %s", part)
		}
	}
	for _, part := range []string{"route.Post(", "route.Patch(", "BearerToken("} {
		if bytes.Contains(src, []byte(part)) {
			t.Fatalf("unsafe generated fragment %s", part)
		}
	}
}
