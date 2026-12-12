package apigen

import (
	"bytes"
	"testing"
)

func TestResourcePaginationContract(t *testing.T) {
	src, err := GenerateResourceHandlers([]byte(resourceFixture), Options{AppModule: "example.com/app"}, []string{"id", "name"})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"parseRegionPage", "strconv.Atoi", "ForPage(page, perPage)", "page, perPage := 1, 25", "n > 1000000", "n > 100", "len(values) != 1", "invalid pagination"} {
		if !bytes.Contains(src, []byte(v)) {
			t.Fatalf("missing %q", v)
		}
	}
	for _, v := range []string{"ForPage(1, 50)", "route.Get(", "password_hash"} {
		if bytes.Contains(src, []byte(v)) {
			t.Fatalf("unexpected %q", v)
		}
	}
}
