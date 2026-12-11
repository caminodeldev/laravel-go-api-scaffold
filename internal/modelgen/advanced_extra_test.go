package modelgen

import (
	"strings"
	"testing"
)

func TestMVP01FailClosedMetadata(t *testing.T) {
	for _, badCatalog := range []string{
		`[]`,
		`[{"schema":"core","name":"roles","columns":[{"name":"id"}]}]`,
		`[{"schema":"core","name":"users","columns":[{"name":"different"}]}]`,
		`[` + metaUser + `,` + metaUser + `]`,
	} {
		if _, err := GenerateEnhanced([]byte(metaUser), []byte(badCatalog), AdvancedOptions{}); err == nil {
			t.Fatalf("catalog accepted: %s", badCatalog)
		}
	}
}
func TestMVP01PivotRequiresCompositeUnique(t *testing.T) {
	joinNoUnique := strings.Replace(metaJoin, `{"type":"p","columns":["id_user","id_role"]},`, "", 1)
	catalog := "[" + strings.Join([]string{metaUser, metaRole, joinNoUnique}, ",") + "]"
	src, err := GenerateEnhanced([]byte(metaUser), []byte(catalog), AdvancedOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src), "belongs_to_many") {
		t.Fatal("non-unique pivot must not generate many-to-many")
	}
}
