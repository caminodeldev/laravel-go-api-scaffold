package modelgen

import (
	"strings"
	"testing"
)

const metaUser = `{"schema":"core","name":"users","columns":[{"name":"id","udt_name":"int8"}] ,"constraints":[{"type":"p","columns":["id"]}]}`
const metaProfile = `{"schema":"core","name":"profiles","columns":[{"name":"id","udt_name":"int8"},{"name":"id_user","udt_name":"int8"}],"constraints":[{"type":"p","columns":["id"]},{"type":"u","columns":["id_user"]},{"type":"f","columns":["id_user"],"references":{"schema":"core","table":"users","columns":["id"]}}]}`
const metaPost = `{"schema":"core","name":"posts","columns":[{"name":"id","udt_name":"int8"},{"name":"id_user","udt_name":"int8"}],"constraints":[{"type":"p","columns":["id"]},{"type":"f","columns":["id_user"],"references":{"schema":"core","table":"users","columns":["id"]}}]}`
const metaRole = `{"schema":"core","name":"roles","columns":[{"name":"id","udt_name":"int8"}],"constraints":[{"type":"p","columns":["id"]}]}`
const metaJoin = `{"schema":"core","name":"user_roles","columns":[{"name":"id_user","udt_name":"int8"},{"name":"id_role","udt_name":"int8"}],"constraints":[{"type":"p","columns":["id_user","id_role"]},{"type":"f","columns":["id_user"],"references":{"schema":"core","table":"users","columns":["id"]}},{"type":"f","columns":["id_role"],"references":{"schema":"core","table":"roles","columns":["id"]}}]}`

func TestMVP01Relations(t *testing.T) {
	catalog := "[" + strings.Join([]string{metaUser, metaProfile, metaPost, metaRole, metaJoin}, ",") + "]"
	out, err := GenerateEnhanced([]byte(metaUser), []byte(catalog), AdvancedOptions{})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, need := range []string{`Profile *Profile`, `model:"has_one,foreign_key=id_user,local_key=id"`, `Posts`, `[]Post`, `model:"has_many,foreign_key=id_user,local_key=id"`, `Roles`, `[]Role`, `model:"belongs_to_many,table=core.user_roles,parent_column=id_user,related_column=id_role"`} {
		if !strings.Contains(s, need) {
			t.Errorf("missing %s:\n%s", need, s)
		}
	}
	if strings.Contains(s, "UserRoles") {
		t.Errorf("pivot should not become has_many:\n%s", s)
	}
}
func TestMVP01SoftDelete(t *testing.T) {
	input := `{"schema":"core","name":"users","columns":[{"name":"id","udt_name":"int8"},{"name":"deleted_at","udt_name":"timestamptz","nullable":true}],"constraints":[{"type":"p","columns":["id"]}]}`
	out, err := GenerateEnhanced([]byte(input), nil, AdvancedOptions{SoftDelete: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, str := range []string{"func ActiveUser()", "func SoftDeleteUser(", "func RestoreUser(", `WhereNull("deleted_at")`, `db.Values{"deleted_at": time.Now().UTC()}`, `db.Values{"deleted_at": nil}`} {
		if !strings.Contains(string(out), str) {
			t.Errorf("missing %s:\n%s", str, out)
		}
	}
	for _, input := range []string{metaUser, `{"schema":"core","name":"users","columns":[{"name":"id","udt_name":"int8"},{"name":"deleted_at","udt_name":"text","nullable":true}]}`} {
		if _, err := GenerateEnhanced([]byte(input), nil, AdvancedOptions{SoftDelete: true}); err == nil {
			t.Fatal("should reject", input)
		}
	}
}
