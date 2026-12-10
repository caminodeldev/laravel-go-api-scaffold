package modelgen

import (
	"strings"
	"testing"
)

func generateORMFixture(t *testing.T, input string) string {
	t.Helper()
	out, err := Generate([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestORMUUIDCustomPrimaryKey(t *testing.T) {
	s := generateORMFixture(t, `{"schema":"core","name":"cases","columns":[{"name":"case_uuid","udt_name":"uuid"},{"name":"description","udt_name":"text"}],"constraints":[{"name":"cases_pkey","type":"p","columns":["case_uuid"]}]}`)
	if !strings.Contains(s, "ID          string") && !strings.Contains(s, "ID string") && !strings.Contains(s, "ID          string") {
		// gofmt aligns generated fields, so inspect the field independently.
		found := false
		for _, line := range strings.Split(s, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "ID ") && strings.Contains(line, "string") && strings.Contains(line, `db:"case_uuid"`) {
				found = true
			}
		}
		if !found {
			t.Fatalf("UUID PK must be Go ID mapped to case_uuid: %s", s)
		}
	}
	if !strings.Contains(s, `db:"case_uuid"`) || strings.Contains(s, "CaseUUID string") {
		t.Fatalf("UUID PK mapping lost: %s", s)
	}
}

func TestORMPrimaryKeyCollisionReverseOrder(t *testing.T) {
	s := generateORMFixture(t, `{"schema":"core","name":"units","columns":[{"name":"id","udt_name":"text"},{"name":"id_unit","udt_name":"int8"}],"constraints":[{"name":"pk","type":"p","columns":["id_unit"]}]}`)
	if !strings.Contains(s, "IDColumn") || !strings.Contains(s, `db:"id_unit"`) || !strings.Contains(s, `db:"id"`) {
		t.Fatalf("PK collision in reversed order: %s", s)
	}
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "ID ") && !strings.Contains(line, `db:"id_unit"`) {
			t.Fatalf("Go ID must map to actual PK: %s", line)
		}
	}
}

func TestORMCustomPrimaryKeyBelongsTo(t *testing.T) {
	s := generateORMFixture(t, `{"schema":"core","name":"units","columns":[{"name":"id_unit","udt_name":"int8"},{"name":"id_parent_unit","udt_name":"int8","nullable":true}],"constraints":[{"name":"pk","type":"p","columns":["id_unit"]},{"name":"fk","type":"f","columns":["id_parent_unit"],"references":{"schema":"core","table":"units","columns":["id_unit"]}}]}`)
	if !strings.Contains(s, `db:"id_unit"`) || !strings.Contains(s, `model:"belongs_to,foreign_key=id_parent_unit,owner_key=id_unit"`) {
		t.Fatalf("FK must reference real database columns: %s", s)
	}
	if !strings.Contains(s, "ParentUnit") || !strings.Contains(s, "*Unit") {
		t.Fatalf("missing parent relation: %s", s)
	}
}

func TestORMSensitiveColumnWithCustomPK(t *testing.T) {
	s := generateORMFixture(t, `{"schema":"core","name":"users","columns":[{"name":"id_user","udt_name":"int8"},{"name":"password_hash","udt_name":"text"}],"constraints":[{"name":"pk","type":"p","columns":["id_user"]}]}`)
	if !strings.Contains(s, `db:"id_user"`) || !strings.Contains(s, `json:"-" db:"password_hash"`) {
		t.Fatalf("sensitive JSON contract regressed: %s", s)
	}
}

func TestORMCompositeKeyNoSyntheticID(t *testing.T) {
	s := generateORMFixture(t, `{"schema":"core","name":"user_roles","columns":[{"name":"id_user","udt_name":"int8"},{"name":"id_role","udt_name":"int8"}],"constraints":[{"name":"pk","type":"p","columns":["id_user","id_role"]}]}`)
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "ID ") {
			t.Fatalf("composite PK must not synthesize ID: %s", s)
		}
	}
	if !strings.Contains(s, "IDUser") || !strings.Contains(s, "IDRole") {
		t.Fatalf("composite columns missing: %s", s)
	}
}
